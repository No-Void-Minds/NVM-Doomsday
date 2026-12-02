//go:build integration

package testdb

import (
	"strings"
	"testing"
)

// Migrasi 0009 sengaja gagal kalau masih ada registrasi tanpa nama undangan, dan seluruh file dibatalkan.
// Test ini turun ke versi 8, menyiapkan registrasi lama, lalu memastikan migrasi gagal tanpa mengubah skema,
// dan bisa dilanjutkan setelah datanya dibersihkan (force 8, lalu up).
func TestMigrasi0009_GagalKalauAdaRegistrasiTanpaUndangan(t *testing.T) {
	env := Setup(t)
	env.Reset(t)
	// Apa pun hasilnya, database uji dikembalikan ke versi terbaru untuk test berikutnya.
	t.Cleanup(func() {
		env.Exec(t, `TRUNCATE attendees, registrations`)
		if env.QueryInt(t, `SELECT count(*) FROM schema_migrations WHERE dirty`) > 0 {
			if err := env.Migrate("force", "8"); err != nil {
				t.Errorf("force 8: %v", err)
			}
		}
		if err := env.Migrate("up"); err != nil {
			t.Errorf("kembali ke versi terbaru: %v", err)
		}
	})

	if err := env.Migrate("down", "1"); err != nil {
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
	if n := env.QueryInt(t, `SELECT count(*) FROM schema_migrations WHERE version = 9 AND NOT dirty`); n != 1 {
		t.Error("versi bukan 9 bersih setelah pemulihan")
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
