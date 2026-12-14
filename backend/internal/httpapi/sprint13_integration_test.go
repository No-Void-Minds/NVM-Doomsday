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

// Tamu registrasi baru wajib size dari daftar yang sama dengan pendaftar utama.
func TestSize_TamuWajib(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	for _, size := range []string{"", "XXXL", "m"} {
		body := regBody{
			Attendees:      []person{{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku", Size: "M"}, {FullName: "Sari", Size: size}},
			Consent:        true,
			IdempotencyKey: uuid.NewString(),
		}
		e := expectError(t, a.register(body), http.StatusUnprocessableEntity, CodeValidation)
		if fieldMessage(e, "attendees[1].size") != "Pilih size badan." {
			t.Errorf("size %q: fields = %+v", size, e.Error.Fields)
		}
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("%d registrasi tersimpan", n)
	}
}

// Pendaftar utama dan tamu tersimpan tanpa alamat. Klien lama yang masih mengirim address tidak ditolak,
// isinya diabaikan karena kolomnya sudah tidak ada.
func TestSize_TersimpanTanpaAlamat(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	a.ensureTestBatch()
	body := `{"attendees":[{"full_name":"Vina","email":"vina@email.com","account_name":"vipku","address":"Jl. Lama No. 1, Jakarta","size":"XL"},` +
		`{"full_name":"sari","email":"sari@email.com","account_name":"sari","size":"L"}],"consent":true,"idempotency_key":"` + uuid.NewString() + `"}`
	w := a.send(http.MethodPost, "/api/registrations", body)
	if w.Code != http.StatusCreated || decode[regResult](t, w).Type != "vip" {
		t.Fatalf("daftar = %d %s", w.Code, w.Body)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE position = 0 AND size = 'XL'`); n != 1 {
		t.Error("size pendaftar utama tidak tersimpan")
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE position = 1 AND size = 'L'`); n != 1 {
		t.Error("size tamu tidak tersimpan")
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

	// Sejak 0019 tamu boleh punya size, dan tamu lama tanpa size tetap valid.
	if err := insert("guest", 1, "M"); err != nil {
		t.Errorf("tamu dengan size ditolak: %v", err)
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

// legacySize meniru registrasi lama dengan size S atau XXL, yang tidak bisa lagi dipilih lewat API sejak
// size dibatasi M, L, XL. Database tetap menerimanya.
func (a *api) legacySize(code string, position int, size string) {
	a.t.Helper()
	a.env.Exec(a.t, `UPDATE attendees SET size = $3::clothing_size WHERE position = $2 AND registration_id =
		(SELECT id FROM registrations WHERE code = $1)`, code, position, size)
}

func TestSize_SDanXXLDitolakUntukRegistrasiBaru(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	for _, people := range [][]person{
		{{FullName: "Andi", Email: "andi@email.com", AccountName: "andi", Size: "S"}},
		{{FullName: "Andi", Email: "andi@email.com", AccountName: "andi", Size: "XXL"}},
	} {
		e := expectError(t, a.register(newReg(people...)), http.StatusUnprocessableEntity, CodeValidation)
		if fieldMessage(e, "attendees[0].size") != "Pilih size badan." {
			t.Errorf("size %s: %+v", people[0].Size, e.Error.Fields)
		}
	}
	e := expectError(t, a.register(newReg(person{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku", Size: "M"},
		person{FullName: "Tamu", Size: "XXL"})), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees[1].size") != "Pilih size badan." {
		t.Errorf("tamu XXL: %+v", e.Error.Fields)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("%d registrasi tersimpan", n)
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
	// Rombongan VIP 2 orang: size tamu ikut dihitung sejak migrasi 0019.
	// Size lama S dan XXL tetap terhitung.
	vina := a.mustRegister(person{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku", Size: "XL"}, person{FullName: "tamu", Size: "L"})
	a.legacySize(vina.Code, 0, "XXL")
	batal := reg("citra", "M")
	a.legacySize(batal.Code, 0, "S")
	a.cancel(batal.Code)

	a.login()
	s := decode[struct {
		Sizes map[string]int64 `json:"sizes"`
	}](t, a.send(http.MethodGet, "/api/admin/summary", nil))
	want := map[string]int64{"S": 0, "M": 2, "L": 1, "XL": 0, "XXL": 1}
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
	andi := a.mustRegister(person{FullName: "Andi", Email: "andi@email.com", AccountName: "andi", Size: "M"})
	vina := a.mustRegister(person{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku", Size: "XL"}, person{FullName: "sari", Size: "M"})
	a.legacySize(andi.Code, 0, "S")
	a.legacySize(vina.Code, 1, "S")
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
		{"VIP", "sari", "S"},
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

// Tamu dari registrasi sebelum migrasi 0019 tidak punya size. Datanya tetap bisa di-lookup, diekspor (size
// kosong), dan dihitung di rekap, berdampingan dengan tamu baru yang size-nya tersimpan.
func TestSize_TamuLamaTanpaSizeTetapJalan(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipbaru", "viplama")
	baru := a.mustRegister(person{FullName: "Vina", Email: "vina@email.com", AccountName: "vipbaru", Size: "XL"}, person{FullName: "Sari", Size: "L"})
	lama := a.mustRegister(person{FullName: "Lina", Email: "lina@email.com", AccountName: "viplama", Size: "M"}, person{FullName: "Tono", Size: "M"})
	a.legacySize(lama.Code, 0, "S")
	// Meniru data lama: tamu tanpa size. Diizinkan CHECK sejak 0019.
	a.env.Exec(t, `UPDATE attendees SET size = NULL WHERE role = 'guest' AND registration_id =
		(SELECT id FROM registrations WHERE code = $1)`, lama.Code)
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees a JOIN registrations r ON r.id = a.registration_id
		WHERE r.code = $1 AND a.role = 'guest' AND a.size = 'L'`, baru.Code); n != 1 {
		t.Error("size tamu baru tidak tersimpan")
	}

	w := a.lookup("viplama", "lina@email.com")
	if w.Code != http.StatusOK || decode[regResult](t, w).Code != lama.Code {
		t.Fatalf("lookup registrasi lama = %d %s", w.Code, w.Body)
	}

	a.login()
	w = a.send(http.MethodGet, "/api/admin/export?format=csv", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("ekspor = %d %s", w.Code, w.Body)
	}
	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(w.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	sizes := map[string]string{}
	for _, r := range records[1:] {
		sizes[r[5]] = r[7]
	}
	want := map[string]string{"Vina": "XL", "Sari": "L", "Lina": "S", "Tono": ""}
	for name, size := range want {
		if got, ok := sizes[name]; !ok || got != size {
			t.Errorf("ekspor %s size = %q (ada %v), mau %q; baris %v", name, got, ok, size, records)
		}
	}
	if w := a.send(http.MethodGet, "/api/admin/export?format=xlsx", nil); w.Code != http.StatusOK {
		t.Errorf("ekspor xlsx = %d", w.Code)
	}

	s := decode[struct {
		Sizes map[string]int64 `json:"sizes"`
	}](t, a.send(http.MethodGet, "/api/admin/summary", nil))
	if s.Sizes["S"] != 1 || s.Sizes["M"] != 0 || s.Sizes["L"] != 1 || s.Sizes["XL"] != 1 {
		t.Errorf("rekap size = %v", s.Sizes)
	}
}
