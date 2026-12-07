//go:build integration

package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/timezone"
)

// Jadwal batch uji waktu: buka 10 Desember 09.00 WIB, tutup 14 Desember 23.59 WIB (sampai 23:59:59).
var (
	batchOpens  = time.Date(2026, 12, 10, 9, 0, 0, 0, timezone.WIB)
	batchCloses = time.Date(2026, 12, 14, 23, 59, 0, 0, timezone.WIB)
)

const (
	msgNotOpen = "Konfirmasi dibuka lagi Kamis, 10 Desember 2026 pukul 09.00 WIB."
	msgExpired = "Batas konfirmasi sudah lewat (Senin, 14 Desember 2026 pukul 23.59 WIB). Hubungi admin NVM."
)

// newBatch membuat batch lewat API admin dan mengembalikan id-nya.
func (a *api) newBatch(name string, opens, closes *time.Time) string {
	a.t.Helper()
	saved := a.cookie
	if saved == nil {
		a.login()
	}
	defer func() { a.cookie = saved }()
	w := a.send(http.MethodPost, "/api/admin/batches", map[string]any{"name": name, "opens_at": opens, "closes_at": closes})
	if w.Code != http.StatusCreated {
		a.t.Fatalf("buat batch %s = %d %s", name, w.Code, w.Body)
	}
	// Klien membaca isi 201 sebagai JSON, jadi id dari isi balasan harus sama dengan yang di database.
	var body struct{ ID string }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.ID != a.batchID(strings.TrimSpace(name)) {
		a.t.Fatalf("isi balasan buat batch %s = %s (%v)", name, w.Body, err)
	}
	return body.ID
}

func (a *api) check(name string) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": name})
}

// batchOf membaca batch yang tercatat di registrasi, kosong kalau NULL.
func (a *api) batchOf(code string) string {
	a.t.Helper()
	var id *string
	if err := a.env.AppPool(a.t).QueryRow(context.Background(),
		`SELECT batch_id::text FROM registrations WHERE code = $1`, code).Scan(&id); err != nil {
		a.t.Fatalf("batch registrasi %s: %v", code, err)
	}
	if id == nil {
		return ""
	}
	return *id
}

// registerCode mendaftar tanpa membuat batch uji (beda dengan mustRegister), supaya jadwal test tetap berlaku.
func (a *api) registerCode(people ...person) string {
	a.t.Helper()
	w := a.register(newReg(people...))
	if w.Code != http.StatusCreated {
		a.t.Fatalf("pendaftaran %v = %d %s", people, w.Code, w.Body)
	}
	return decode[regResult](a.t, w).Code
}

func TestBatch_SemuaKombinasiWaktu(t *testing.T) {
	a := newAPI(t)
	a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.addNames("regular", "rani")

	cases := []struct {
		name string
		now  time.Time
		code string
		msg  string
	}{
		{"sebelum buka", batchOpens.Add(-time.Second), CodeInviteNotOpen, msgNotOpen},
		{"tepat di menit buka", batchOpens, "", ""},
		{"terbuka", batchOpens.Add(48 * time.Hour), "", ""},
		{"tepat di menit tutup", batchCloses, "", ""},
		{"detik terakhir menit tutup", batchCloses.Add(59 * time.Second), "", ""},
		{"setelah tutup", batchCloses.Add(time.Minute), CodeInviteExpired, msgExpired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a.setNow(c.now)
			w := a.check("rani")
			if c.code == "" {
				got := decode[map[string]any](t, w)
				if w.Code != http.StatusOK || got["tier"] != "regular" || got["closes_at"] != "2026-12-14T16:59:00Z" {
					t.Errorf("cek = %d %s", w.Code, w.Body)
				}
				return
			}
			e := expectError(t, w, http.StatusForbidden, c.code)
			if e.Error.Message != c.msg || fieldMessage(e, "account_name") != c.msg {
				t.Errorf("pesan = %+v", e.Error)
			}
			// Pendaftaran langsung juga ditolak dengan kode yang sama, di kolom nama akun.
			e = expectError(t, a.register(newReg(p("rani", "rani"))), http.StatusForbidden, c.code)
			if fieldMessage(e, "attendees[0].account_name") != c.msg {
				t.Errorf("daftar = %+v", e.Error)
			}
		})
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("%d registrasi tersimpan di luar jadwal", n)
	}
}

// Batch tanpa jadwal, atau tanpa jam tutup, tidak pernah terbuka. Kalau tidak ada batch berjadwal sama sekali,
// pesannya belum dibuka. Batch yang hanya punya jam tutup mengikuti aturan amplop: dihitung sudah lewat.
func TestBatch_JadwalKosongBelumBuka(t *testing.T) {
	a := newAPI(t)
	a.setNow(batchOpens)
	a.addNames("vip", "vina")
	for name, sched := range map[string][2]*time.Time{"Tanpa jadwal": {nil, nil}, "Tanpa tutup": {&batchOpens, nil}} {
		a.newBatch(name, sched[0], sched[1])
		e := expectError(t, a.check("vina"), http.StatusForbidden, CodeInviteNotOpen)
		if e.Error.Message != "Konfirmasi belum dibuka. Hubungi admin NVM untuk jadwalnya." {
			t.Errorf("%s: pesan = %q", name, e.Error.Message)
		}
	}
	a.newBatch("Tanpa buka", nil, &batchCloses)
	if e := expectError(t, a.check("vina"), http.StatusForbidden, CodeInviteExpired); e.Error.Message != msgExpired {
		t.Errorf("tanpa buka: pesan = %q", e.Error.Message)
	}
}

// Nama tidak terikat batch: nama mana pun di daftar bisa mendaftar di batch terbuka mana pun, ditolak di jeda
// antar batch dengan jam buka batch berikutnya, dan ditolak setelah batch terakhir tutup.
func TestBatch_NamaManaPunDiBatchTerbuka(t *testing.T) {
	a := newAPI(t)
	b1 := a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	b2Opens, b2Closes := batchOpens.Add(7*24*time.Hour), batchCloses.Add(5*24*time.Hour)
	b2 := a.newBatch("Gelombang 2", &b2Opens, &b2Closes)
	a.addNames("regular", "rani", "rudi")
	a.addNames("vip", "vina")

	a.setNow(batchOpens.Add(time.Hour))
	if got := a.batchOf(a.registerCode(p("rani", "rani"))); got != b1 {
		t.Errorf("rani di batch %q, mau %q", got, b1)
	}

	// Jeda antar batch: pesan menyebut jam buka Gelombang 2.
	a.setNow(batchCloses.Add(24 * time.Hour))
	gap := "Konfirmasi dibuka lagi Kamis, 17 Desember 2026 pukul 09.00 WIB."
	for _, name := range []string{"rudi", "vina"} {
		if e := expectError(t, a.check(name), http.StatusForbidden, CodeInviteNotOpen); e.Error.Message != gap {
			t.Errorf("%s di jeda = %q", name, e.Error.Message)
		}
	}
	e := expectError(t, a.register(newReg(p("rudi", "rudi"))), http.StatusForbidden, CodeInviteNotOpen)
	if fieldMessage(e, "attendees[0].account_name") != gap {
		t.Errorf("daftar di jeda = %+v", e.Error)
	}

	a.setNow(b2Opens.Add(time.Hour))
	reg := a.register(newReg(p("vina", "vina"), p("tamu", "tamu")))
	if reg.Code != http.StatusCreated {
		t.Fatalf("vina di gelombang 2 = %d %s", reg.Code, reg.Body)
	}
	if got := a.batchOf(decode[regResult](t, reg).Code); got != b2 {
		t.Errorf("vina di batch %q, mau %q", got, b2)
	}

	// Setelah batch terakhir: sudah lewat, jamnya jam tutup Gelombang 2.
	a.setNow(b2Closes.Add(time.Minute))
	last := "Batas konfirmasi sudah lewat (Sabtu, 19 Desember 2026 pukul 23.59 WIB). Hubungi admin NVM."
	if e := expectError(t, a.check("rudi"), http.StatusForbidden, CodeInviteExpired); e.Error.Message != last {
		t.Errorf("setelah terakhir = %q", e.Error.Message)
	}
	expectError(t, a.register(newReg(p("rudi", "rudi"))), http.StatusForbidden, CodeInviteExpired)
}

// Dua batch terbuka bersamaan: account-check menampilkan tutup paling akhir, registrasi dicatat di batch yang
// tutup paling awal.
func TestBatch_DuaBatchTerbuka(t *testing.T) {
	a := newAPI(t)
	awal := a.newBatch("Awal", &batchOpens, &batchCloses)
	lateOpens, lateCloses := batchOpens.Add(48*time.Hour), batchCloses.Add(6*24*time.Hour)
	a.newBatch("Akhir", &lateOpens, &lateCloses)
	a.addNames("regular", "rani")

	a.setNow(lateOpens.Add(time.Hour))
	got := decode[map[string]any](t, a.check("rani"))
	if got["closes_at"] != "2026-12-20T16:59:00Z" {
		t.Errorf("closes_at = %v", got["closes_at"])
	}
	if id := a.batchOf(a.registerCode(p("rani", "rani"))); id != awal {
		t.Errorf("registrasi di batch %q, mau %q", id, awal)
	}
}

// Cek nama lolos saat batch terbuka, tapi jam tutup lewat sebelum tombol Kirim: ditolak saat mendaftar.
func TestBatch_TutupDiAntaraCekDanKirim(t *testing.T) {
	a := newAPI(t)
	a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.addNames("regular", "rani")

	a.setNow(batchCloses.Add(59 * time.Second))
	if w := a.check("rani"); w.Code != http.StatusOK {
		t.Fatalf("cek di detik terakhir = %d %s", w.Code, w.Body)
	}
	a.setNow(batchCloses.Add(time.Minute))
	e := expectError(t, a.register(newReg(p("rani", "rani"))), http.StatusForbidden, CodeInviteExpired)
	if fieldMessage(e, "attendees[0].account_name") != msgExpired {
		t.Errorf("daftar = %+v", e.Error)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("%d registrasi tersimpan setelah tutup", n)
	}
}

// Nama yang sudah terdaftar tetap account_taken dan kartunya tetap bisa dibuka setelah batch tutup.
func TestBatch_SetelahTutupKartuTetapBisaDibuka(t *testing.T) {
	a := newAPI(t)
	a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.addNames("regular", "rani")
	a.setNow(batchOpens.Add(time.Hour))
	reg := a.register(newReg(p("rani", "rani")))
	if reg.Code != http.StatusCreated {
		t.Fatalf("daftar = %d %s", reg.Code, reg.Body)
	}
	code := decode[regResult](t, reg).Code

	a.setNow(batchCloses.Add(24 * time.Hour))
	expectError(t, a.check("rani"), http.StatusConflict, CodeAccountTaken)
	got := decode[regResult](t, a.lookup("rani", "rani@email.com"))
	if got.Code != code || got.Status != "confirmed" {
		t.Errorf("lihat kartu setelah tutup = %+v", got)
	}
}

func TestBatch_APIAdmin(t *testing.T) {
	a := newAPI(t)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/batches"}, {http.MethodPost, "/api/admin/batches"}, {http.MethodPatch, "/api/admin/batches/x"},
	} {
		expectError(t, a.send(c.method, c.path, map[string]any{"name": "x"}), http.StatusUnauthorized, CodeUnauthorized)
	}
	a.login()
	a.setNow(batchOpens.Add(time.Hour))
	id := a.newBatch("  Gelombang 1  ", &batchOpens, &batchCloses)
	a.newBatch("Belum", nil, nil)
	a.addNames("vip", "rani", "budi")
	a.mustRegister(p("rani", "rani"), p("tamu", "tamu"))

	type batchList struct {
		Batches []batchResponse `json:"batches"`
	}
	got := decode[batchList](t, a.send(http.MethodGet, "/api/admin/batches", nil))
	// Batch uji ikut terbentuk oleh mustRegister, urut terakhir karena dibuat paling akhir. Registrasi dicatat di
	// Gelombang 1 karena tutup lebih awal dari batch uji.
	if len(got.Batches) != 3 {
		t.Fatalf("batch = %+v", got.Batches)
	}
	g := got.Batches[0]
	if g.Name != "Gelombang 1" || g.State != "open" || g.ActiveRegistrations != 1 ||
		g.OpensAt == nil || !g.OpensAt.Equal(batchOpens) || got.Batches[1].State != "not_open" {
		t.Errorf("daftar batch = %+v", got.Batches)
	}

	// Ubah jadwal: detik diabaikan, dan status langsung mengikuti.
	newCloses := batchOpens.Add(30*time.Minute + 45*time.Second)
	w := a.send(http.MethodPatch, "/api/admin/batches/"+id, map[string]any{"name": "Gelombang 1", "opens_at": batchOpens, "closes_at": newCloses})
	if w.Code != http.StatusNoContent {
		t.Fatalf("ubah batch = %d %s", w.Code, w.Body)
	}
	got = decode[batchList](t, a.send(http.MethodGet, "/api/admin/batches", nil))
	if g := got.Batches[0]; g.State != "closed" || !g.ClosesAt.Equal(batchOpens.Add(30*time.Minute)) {
		t.Errorf("setelah ubah = %+v", g)
	}

	bad := map[string]map[string]any{
		"Nama batch wajib diisi.":           {"name": "  "},
		"Nama batch sudah dipakai.":         {"name": "gelombang 1"},
		"Jam buka harus sebelum jam tutup.": {"name": "Terbalik", "opens_at": batchCloses, "closes_at": batchOpens},
	}
	for msg, body := range bad {
		e := expectError(t, a.send(http.MethodPost, "/api/admin/batches", body), http.StatusUnprocessableEntity, CodeValidation)
		if e.Error.Message != msg {
			t.Errorf("%v = %q, mau %q", body, e.Error.Message, msg)
		}
	}
	expectError(t, a.send(http.MethodPatch, "/api/admin/batches/"+id[:8], map[string]any{"name": "x"}), http.StatusNotFound, CodeNotFound)

	// Ringkasan: peserta terkonfirmasi per batch.
	s := decode[struct {
		Batches []struct {
			Name               string `json:"name"`
			ConfirmedAttendees int64  `json:"confirmed_attendees"`
		} `json:"batches"`
	}](t, a.send(http.MethodGet, "/api/admin/summary", nil))
	if len(s.Batches) != 3 || s.Batches[0].Name != "Gelombang 1" || s.Batches[0].ConfirmedAttendees != 2 || s.Batches[1].ConfirmedAttendees != 0 {
		t.Errorf("ringkasan per batch = %+v", s.Batches)
	}
}

func ptr[T any](v T) *T { return &v }
