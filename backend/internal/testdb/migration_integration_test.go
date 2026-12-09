//go:build integration

package testdb

import (
	"strconv"
	"strings"
	"testing"
)

const latestVersion = 18

// restoreLatest: apa pun hasil test migrasi, database uji dikembalikan ke versi terbaru untuk test berikutnya.
// Versi yang dirty dipaksa mundur satu dulu, sama seperti langkah pemulihan di komentar migrasi.
func restoreLatest(t *testing.T, env *Env) {
	t.Cleanup(func() {
		env.Exec(t, `TRUNCATE attendees, registrations`)
		if v := env.QueryInt(t, `SELECT coalesce(max(version), 0) FROM schema_migrations WHERE dirty`); v > 0 {
			if err := env.Migrate("force", strconv.FormatInt(v-1, 10)); err != nil {
				t.Errorf("force %d: %v", v-1, err)
			}
		}
		if err := env.Migrate("up"); err != nil {
			t.Errorf("kembali ke versi terbaru: %v", err)
		}
	})
}

// Migrasi 0009 sengaja gagal kalau masih ada registrasi tanpa nama undangan, dan seluruh file dibatalkan.
// Test ini turun ke versi 8, menyiapkan registrasi lama, lalu memastikan migrasi gagal tanpa mengubah skema,
// dan bisa dilanjutkan setelah datanya dibersihkan (force 8, lalu up).
func TestMigrasi0009_GagalKalauAdaRegistrasiTanpaUndangan(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	restoreLatest(t, env)

	if err := env.Migrate("goto", "8"); err != nil {
		t.Fatal(err)
	}
	// Down mengembalikan kapasitas dengan nilai bawaan 200 dan nama tabel lama.
	if n := env.QueryInt(t, `SELECT count(*) FROM event_config WHERE capacity = 200`); n != 1 {
		t.Error("down tidak mengembalikan capacity 200")
	}
	env.Exec(t, `INSERT INTO registrations (code, type, status, idempotency_key, consent_at)
		VALUES ('NVM-DD-ABCDEF', 'solo', 'confirmed', gen_random_uuid(), now())`)

	err := env.Migrate("up")
	if err == nil || !strings.Contains(err.Error(), "registrations_invited_account_required") {
		t.Fatalf("migrasi dengan registrasi tanpa undangan = %v", err)
	}
	// Dibatalkan seluruhnya: tabel lama dan kapasitas masih ada.
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'vip_accounts'`); n != 1 {
		t.Error("vip_accounts sudah di-rename padahal migrasi gagal")
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'event_config' AND column_name = 'capacity'`); n != 1 {
		t.Error("capacity terhapus padahal migrasi gagal")
	}

	// Langkah pemulihan yang ditulis di komentar migrasi.
	if err := env.Migrate("force", "8"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `TRUNCATE attendees, registrations`)
	if err := env.Migrate("up"); err != nil {
		t.Fatalf("migrasi setelah data dibersihkan: %v", err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM schema_migrations WHERE version = $1 AND NOT dirty`, latestVersion); n != 1 {
		t.Error("versi bukan versi terbaru yang bersih setelah pemulihan")
	}
}

// Rename tabel tidak boleh menghilangkan izin backend: doomsday_app tetap bisa SELECT, INSERT, UPDATE,
// dan tetap tidak bisa DELETE.
func TestMigrasi0009_GrantDoomsdayApp(t *testing.T) {
	env := Setup(t)
	for _, priv := range []string{"SELECT", "INSERT", "UPDATE"} {
		if n := env.QueryInt(t, `SELECT count(*) WHERE has_table_privilege('doomsday_app', 'invited_accounts', $1)`, priv); n != 1 {
			t.Errorf("doomsday_app tanpa %s di invited_accounts", priv)
		}
	}
	if n := env.QueryInt(t, `SELECT count(*) WHERE has_table_privilege('doomsday_app', 'invited_accounts', 'DELETE')`); n != 0 {
		t.Error("doomsday_app punya DELETE di invited_accounts")
	}
	if n := env.QueryInt(t, `SELECT count(*) WHERE has_type_privilege('doomsday_app', 'invite_tier', 'USAGE')`); n != 1 {
		t.Error("doomsday_app tidak bisa memakai tipe invite_tier")
	}
}

// Data lama di versi 9: nama undangan masuk "Batch 1" tanpa jadwal, alamat hilang, size tetap.
func TestMigrasi0010_DataLama(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	restoreLatest(t, env)

	if err := env.Migrate("goto", "9"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `INSERT INTO invited_accounts (account_name, account_key, tier) VALUES ('Vina', 'vina', 'vip'), ('budi', 'budi', 'regular')`)
	env.Exec(t, `INSERT INTO registrations (code, type, status, idempotency_key, consent_at, invited_account_id)
		SELECT 'NVM-DD-ABCDEF', 'vip', 'confirmed', gen_random_uuid(), now(), id FROM invited_accounts WHERE account_key = 'vina'`)
	env.Exec(t, `INSERT INTO attendees (registration_id, role, position, full_name, email, account_name, address, size)
		SELECT id, 'primary', 0, 'Vina', 'vina@email.com', 'vina', 'Jl. Merdeka No. 1, Jakarta', 'XL' FROM registrations`)
	env.Exec(t, `INSERT INTO attendees (registration_id, role, position, full_name, email, account_name)
		SELECT id, 'guest', 1, 'Sari', 'sari@email.com', 'sari' FROM registrations`)

	// Berhenti di 10: batch per nama dilepas lagi di 0012.
	if err := env.Migrate("goto", "10"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM invited_accounts i JOIN invite_batches b ON b.id = i.batch_id
		WHERE b.name = 'Batch 1' AND b.opens_at IS NULL AND b.closes_at IS NULL`); n != 2 {
		t.Errorf("%d nama masuk Batch 1 tanpa jadwal, mau 2", n)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'attendees' AND column_name = 'address'`); n != 0 {
		t.Error("kolom address masih ada")
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM attendees WHERE (position = 0 AND size = 'XL') OR (position = 1 AND size IS NULL)`); n != 2 {
		t.Error("size berubah karena migrasi")
	}
	// Batch tidak boleh kosong lagi untuk nama baru.
	err := env.ExecErr(`INSERT INTO invited_accounts (account_name, account_key, tier) VALUES ('baru', 'baru', 'regular')`)
	if err == nil || !strings.Contains(err.Error(), "batch_id") {
		t.Errorf("nama tanpa batch = %v", err)
	}
}

// Pendaftar utama tanpa size (data dari sebelum Sprint 13) membuat 0010 gagal dan dibatalkan seluruhnya.
// Di versi 9 baris semacam itu hanya bisa ada karena CHECK lama dipasang NOT VALID, jadi test meniru keadaan itu.
func TestMigrasi0010_GagalKalauPendaftarTanpaSize(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	restoreLatest(t, env)

	if err := env.Migrate("goto", "9"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `INSERT INTO invited_accounts (account_name, account_key, tier) VALUES ('lama', 'lama', 'regular')`)
	env.Exec(t, `INSERT INTO registrations (code, type, status, idempotency_key, consent_at, invited_account_id)
		SELECT 'NVM-DD-ABCDEF', 'solo', 'confirmed', gen_random_uuid(), now(), id FROM invited_accounts`)
	env.Exec(t, `ALTER TABLE attendees DROP CONSTRAINT attendees_primary_address_size`)
	env.Exec(t, `INSERT INTO attendees (registration_id, role, position, full_name, email, account_name)
		SELECT id, 'primary', 0, 'Lama', 'lama@email.com', 'lama' FROM registrations`)
	env.Exec(t, `ALTER TABLE attendees ADD CONSTRAINT attendees_primary_address_size
		CHECK (CASE WHEN role = 'primary' THEN size IS NOT NULL ELSE address IS NULL AND size IS NULL END) NOT VALID`)

	err := env.Migrate("up")
	if err == nil || !strings.Contains(err.Error(), "attendees_primary_size") {
		t.Fatalf("migrasi dengan pendaftar tanpa size = %v", err)
	}
	// Dibatalkan seluruhnya: tabel batch belum ada dan alamat masih ada.
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'invite_batches'`); n != 0 {
		t.Error("invite_batches terbentuk padahal migrasi gagal")
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'attendees' AND column_name = 'address'`); n != 1 {
		t.Error("address terhapus padahal migrasi gagal")
	}

	// Langkah pemulihan di komentar migrasi: lengkapi size, force 9, lalu up.
	if err := env.Migrate("force", "9"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `UPDATE attendees SET size = 'M' WHERE position = 0`)
	if err := env.Migrate("up"); err != nil {
		t.Fatalf("migrasi setelah size dilengkapi: %v", err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM schema_migrations WHERE version = $1 AND NOT dirty`, latestVersion); n != 1 {
		t.Error("versi bukan versi terbaru yang bersih setelah pemulihan")
	}
}

func TestMigrasi0010_GrantDoomsdayApp(t *testing.T) {
	env := Setup(t)
	for _, priv := range []string{"SELECT", "INSERT", "UPDATE"} {
		if n := env.QueryInt(t, `SELECT count(*) WHERE has_table_privilege('doomsday_app', 'invite_batches', $1)`, priv); n != 1 {
			t.Errorf("doomsday_app tanpa %s di invite_batches", priv)
		}
	}
	if n := env.QueryInt(t, `SELECT count(*) WHERE has_table_privilege('doomsday_app', 'invite_batches', 'DELETE')`); n != 0 {
		t.Error("doomsday_app punya DELETE di invite_batches")
	}
}

// Batch lama mendapat kode link acak masing-masing (default volatile dievaluasi per baris), dengan alfabet
// kode registrasi. Batch baru yang ditulis langsung lewat SQL juga otomatis dapat kode.
func TestMigrasi0011_KodeLinkBatch(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	restoreLatest(t, env)

	if err := env.Migrate("goto", "10"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `INSERT INTO invite_batches (name) SELECT 'Batch ' || g FROM generate_series(1, 30) g`)
	if err := env.Migrate("up"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(DISTINCT link_code) FROM invite_batches WHERE link_code ~ '^[A-HJKMNP-Z2-9]{8}$'`); n != 30 {
		t.Errorf("%d kode link unik yang sah, mau 30", n)
	}
	env.Exec(t, `INSERT INTO invite_batches (name) VALUES ('Baru')`)
	if n := env.QueryInt(t, `SELECT count(*) FROM invite_batches WHERE name = 'Baru' AND length(link_code) = 8`); n != 1 {
		t.Error("batch baru tanpa kode link")
	}
	err := env.ExecErr(`UPDATE invite_batches SET link_code = (SELECT link_code FROM invite_batches WHERE name = 'Batch 1') WHERE name = 'Batch 2'`)
	if err == nil || !strings.Contains(err.Error(), "invite_batches_link_code_key") {
		t.Errorf("kode kembar = %v", err)
	}
	if err := env.ExecErr(`UPDATE invite_batches SET link_code = 'ABCDEFG0' WHERE name = 'Baru'`); err == nil {
		t.Error("kode dengan 0 diterima")
	}

	// Down menghapus kolom dan fungsinya, up memasangnya lagi.
	if err := env.Migrate("goto", "10"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'invite_batches' AND column_name = 'link_code'`); n != 0 {
		t.Error("link_code masih ada setelah down")
	}
}

// 0012 melepas batch dari nama: invited_accounts.batch_id hilang, registrations.batch_id baru (NULL untuk data
// lama). Down mengembalikan semua nama ke batch paling awal, atau ke "Batch 1" baru kalau belum ada batch.
func TestMigrasi0012_BatchTidakPerNama(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	restoreLatest(t, env)

	if err := env.Migrate("goto", "11"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `INSERT INTO invite_batches (name, created_at) VALUES ('Awal', now() - interval '2 day'), ('Kedua', now() - interval '1 day')`)
	env.Exec(t, `INSERT INTO invited_accounts (account_name, account_key, tier, batch_id)
		SELECT 'vina', 'vina', 'vip', id FROM invite_batches WHERE name = 'Kedua'`)
	env.Exec(t, `INSERT INTO registrations (code, type, status, idempotency_key, consent_at, invited_account_id)
		SELECT 'NVM-DD-ABCDEF', 'vip', 'confirmed', gen_random_uuid(), now(), id FROM invited_accounts`)

	if err := env.Migrate("up"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'invited_accounts' AND column_name = 'batch_id'`); n != 0 {
		t.Error("invited_accounts.batch_id masih ada")
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM registrations WHERE batch_id IS NULL`); n != 1 {
		t.Error("registrasi lama tidak NULL")
	}
	env.Exec(t, `INSERT INTO invited_accounts (account_name, account_key, tier) VALUES ('budi', 'budi', 'regular')`)
	if err := env.ExecErr(`UPDATE registrations SET batch_id = gen_random_uuid()`); err == nil {
		t.Error("batch_id tanpa batch diterima")
	}
	env.Exec(t, `UPDATE registrations SET batch_id = (SELECT id FROM invite_batches WHERE name = 'Kedua')`)

	// Down dengan data: semua nama ke batch paling awal, kolom registrasi hilang.
	if err := env.Migrate("goto", "11"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM invited_accounts i JOIN invite_batches b ON b.id = i.batch_id WHERE b.name = 'Awal'`); n != 2 {
		t.Errorf("%d nama di batch Awal, mau 2", n)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'registrations' AND column_name = 'batch_id'`); n != 0 {
		t.Error("registrations.batch_id masih ada setelah down")
	}

	// Down tanpa batch sama sekali: "Batch 1" dibuat untuk menampung nama.
	if err := env.Migrate("up"); err != nil {
		t.Fatal(err)
	}
	env.Exec(t, `DELETE FROM invite_batches`)
	if err := env.Migrate("goto", "11"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM invited_accounts i JOIN invite_batches b ON b.id = i.batch_id WHERE b.name = 'Batch 1'`); n != 2 {
		t.Errorf("%d nama di Batch 1 baru, mau 2", n)
	}
}

// 0013 menambah show_until dengan CHECK, down menghapus kolomnya tanpa menyentuh data acara lain.
func TestMigrasi0013_ShowUntil(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	restoreLatest(t, env)

	env.Exec(t, `UPDATE event_config SET show_at = '2026-12-16 18:00+07', show_until = '2026-12-16 23:00+07'`)
	if err := env.ExecErr(`UPDATE event_config SET show_at = NULL`); err == nil {
		t.Error("show_until tanpa show_at diterima")
	}
	if err := env.Migrate("goto", "12"); err != nil {
		t.Fatal(err)
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'event_config' AND column_name = 'show_until'`); n != 0 {
		t.Error("show_until masih ada setelah down")
	}
	if n := env.QueryInt(t, `SELECT count(*) FROM event_config WHERE show_at = '2026-12-16 18:00+07'`); n != 1 {
		t.Error("show_at hilang setelah down")
	}
}
