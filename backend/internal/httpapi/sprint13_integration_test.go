//go:build integration

package httpapi

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSize_WajibUntukPendaftarUtama(t *testing.T) {
	a := newAPI(t)
	body := regBody{
		Attendees:      []person{{FullName: "Budi", Email: "budi@email.com", AccountName: "budi"}},
		Consent:        true,
		IdempotencyKey: uuid.NewString(),
	}
	e := expectError(t, a.register(body), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees[0].size") != "Pilih size badan." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
	// Alamat sudah dihapus: tidak ada lagi pesan untuk kolom itu.
	if fieldMessage(e, "attendees[0].address") != "" {
		t.Errorf("alamat masih divalidasi: %+v", e.Error.Fields)
	}

	body.Attendees[0].Size = "XXXL"
	e = expectError(t, a.register(body), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees[0].size") == "" {
		t.Errorf("size XXXL lolos: %+v", e.Error.Fields)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("%d registrasi tersimpan", n)
	}
}

func TestSize_TamuDitolak(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	guest := person{FullName: "Sari", Email: "sari@email.com", AccountName: "sari", Size: "L"}
	e := expectError(t, a.register(newReg(p("vina", "vipku"), guest)), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees[1].size") != "Size hanya diisi pendaftar utama." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
}

// Pendaftar utama dan tamu tersimpan tanpa alamat. Klien lama yang masih mengirim address tidak ditolak,
// isinya diabaikan karena kolomnya sudah tidak ada.
func TestSize_TersimpanTanpaAlamat(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	a.ensureTestBatch()
	body := `{"attendees":[{"full_name":"Vina","email":"vina@email.com","account_name":"vipku","address":"Jl. Lama No. 1, Jakarta","size":"XL"},` +
		`{"full_name":"sari","email":"sari@email.com","account_name":"sari"}],"consent":true,"idempotency_key":"` + uuid.NewString() + `"}`
	w := a.send(http.MethodPost, "/api/registrations", body)
	if w.Code != http.StatusCreated || decode[regResult](t, w).Type != "vip" {
		t.Fatalf("daftar = %d %s", w.Code, w.Body)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE position = 0 AND size = 'XL'`); n != 1 {
		t.Error("size pendaftar utama tidak tersimpan")
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE position = 1 AND size IS NULL`); n != 1 {
		t.Error("tamu menyimpan size")
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'attendees' AND column_name = 'address'`); n != 0 {
		t.Error("kolom attendees.address masih ada")
	}
}

// Kalau validasi aplikasi terlewati (misalnya input manual), CHECK database tetap menolak. Dijalankan sebagai
// doomsday_app, sekaligus membuktikan izin INSERT.
func TestSize_CheckDatabase(t *testing.T) {
	a := newAPI(t)
	res := a.mustRegister(p("budi", "budi"))
	pool := a.env.AppPool(t)
	ctx := context.Background()
	insert := func(role string, position int, size any) error {
		_, err := pool.Exec(ctx, `
			INSERT INTO attendees (registration_id, role, position, full_name, email, account_name, size)
			SELECT id, $2::attendee_role, $3, 'Uji', $4, 'uji', $5::clothing_size FROM registrations WHERE code = $1`,
			res.Code, role, position, uuid.NewString()[:8]+"@email.com", size)
		return err
	}
	constraint := func(err error) string {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			return pgErr.ConstraintName
		}
		return ""
	}

	if err := insert("guest", 1, "M"); constraint(err) != "attendees_primary_size" {
		t.Errorf("tamu dengan size: %v", err)
	}
	if err := insert("guest", 2, nil); err != nil {
		t.Errorf("tamu tanpa size ditolak: %v", err)
	}
	_, err := pool.Exec(ctx, `UPDATE attendees SET size = NULL WHERE position = 0`)
	if constraint(err) != "attendees_primary_size" {
		t.Errorf("pendaftar utama tanpa size: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO attendees (registration_id, role, position, full_name, email, account_name, size)
		SELECT id, 'guest', 3, 'Uji', 'x3@email.com', 'uji', 'XXXL' FROM registrations WHERE code = $1`, res.Code); err == nil {
		t.Error("size di luar enum diterima")
	}
}

func TestRingkasan_JumlahSize(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	reg := func(name, size string, extra ...person) regResult {
		return a.mustRegister(append([]person{{FullName: name, Email: name + "@email.com", AccountName: name, Size: size}}, extra...)...)
	}
	reg("andi", "M")
	reg("budi", "M")
	// Rombongan VIP 2 orang: hanya size pendaftar utamanya yang dihitung.
	a.mustRegister(person{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku", Size: "XXL"}, p("tamu", "tamu"))
	batal := reg("citra", "S")
	a.cancel(batal.Code)

	a.login()
	s := decode[struct {
		Sizes map[string]int64 `json:"sizes"`
	}](t, a.send(http.MethodGet, "/api/admin/summary", nil))
	want := map[string]int64{"S": 0, "M": 2, "L": 0, "XL": 0, "XXL": 1}
	if len(s.Sizes) != len(want) {
		t.Errorf("size = %v", s.Sizes)
	}
	for k, v := range want {
		if s.Sizes[k] != v {
			t.Errorf("terkonfirmasi %s = %d, mau %d", k, s.Sizes[k], v)
		}
	}
}

func TestEkspor_SizeDanTipeTanpaAlamat(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	a.mustRegister(person{FullName: "Andi", Email: "andi@email.com", AccountName: "andi", Size: "S"})
	a.mustRegister(person{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku", Size: "XL"}, p("sari", "sari"))
	a.login()
	w := a.send(http.MethodGet, "/api/admin/export?format=csv", nil)
	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(w.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(records[0][6:8], "|") != "Email|Size" || strings.Contains(strings.Join(records[0], "|"), "Alamat") {
		t.Fatalf("judul kolom = %v", records[0])
	}
	type line struct{ typ, name, size string }
	want := []line{
		{"Regular", "Andi", "S"},
		{"VIP", "Vina", "XL"},
		{"VIP", "sari", ""},
	}
	for i, wl := range want {
		r := records[i+1]
		if got := (line{r[2], r[5], r[7]}); got != wl {
			t.Errorf("baris %d = %+v, mau %+v", i+1, got, wl)
		}
	}
}

func TestEvent_ExchangeAt(t *testing.T) {
	a := newAPI(t)
	ev := decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if v, ok := ev["exchange_at"]; !ok || v != nil {
		t.Errorf("exchange_at kosong = %v (ada %v)", v, ok)
	}
	a.env.Exec(t, `UPDATE event_config SET exchange_at = '2026-12-16 17:00+07'`)
	ev = decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if ev["exchange_at"] != "2026-12-16T10:00:00Z" {
		t.Errorf("exchange_at = %v", ev["exchange_at"])
	}
}

func TestEvent_ExchangeUntil(t *testing.T) {
	a := newAPI(t)
	ev := decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if v, ok := ev["exchange_until"]; !ok || v != nil {
		t.Errorf("exchange_until kosong = %v (ada %v)", v, ok)
	}
	a.env.Exec(t, `UPDATE event_config SET exchange_at = '2026-12-16 19:00+07', exchange_until = '2026-12-16 20:00+07'`)
	ev = decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if ev["exchange_until"] != "2026-12-16T13:00:00Z" {
		t.Errorf("exchange_until = %v", ev["exchange_until"])
	}
}
