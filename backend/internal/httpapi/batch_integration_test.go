//go:build integration

package httpapi

import (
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
	msgNotOpen = "Undangan kamu dibuka Kamis, 10 Desember 2026 pukul 09.00 WIB."
	msgExpired = "Batas konfirmasi undangan ini sudah lewat (Senin, 14 Desember 2026 pukul 23.59 WIB). Hubungi admin NVM."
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

func TestBatch_SemuaKombinasiWaktu(t *testing.T) {
	a := newAPI(t)
	id := a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.inviteTo("regular", id, "rani")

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

// Batch tanpa jadwal, atau dengan salah satu jam kosong, dianggap belum buka.
func TestBatch_JadwalKosongBelumBuka(t *testing.T) {
	a := newAPI(t)
	a.setNow(batchOpens)
	for name, sched := range map[string][2]*time.Time{
		"Tanpa jadwal": {nil, nil}, "Tanpa tutup": {&batchOpens, nil}, "Tanpa buka": {nil, &batchCloses},
	} {
		id := a.newBatch(name, sched[0], sched[1])
		account := "nama_" + id[:8]
		a.inviteTo("vip", id, account)
		e := expectError(t, a.check(account), http.StatusForbidden, CodeInviteNotOpen)
		if sched[0] == nil && e.Error.Message != "Undangan kamu belum dibuka. Hubungi admin NVM untuk jadwalnya." {
			t.Errorf("%s: pesan = %q", name, e.Error.Message)
		}
	}
}

// Cek nama lolos saat batch terbuka, tapi jam tutup lewat sebelum tombol Kirim: ditolak saat mendaftar.
func TestBatch_TutupDiAntaraCekDanKirim(t *testing.T) {
	a := newAPI(t)
	id := a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.inviteTo("regular", id, "rani")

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
	id := a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.inviteTo("regular", id, "rani")
	a.setNow(batchOpens.Add(time.Hour))
	reg := a.mustRegister(p("rani", "rani"))

	a.setNow(batchCloses.Add(24 * time.Hour))
	expectError(t, a.check("rani"), http.StatusConflict, CodeAccountTaken)
	got := decode[regResult](t, a.lookup("rani", "rani@email.com"))
	if got.Code != reg.Code || got.Status != "confirmed" {
		t.Errorf("lihat kartu setelah tutup = %+v", got)
	}
}

func TestBatch_PindahBatch(t *testing.T) {
	a := newAPI(t)
	tutup := batchOpens.Add(-24 * time.Hour)
	lama := a.newBatch("Lama", ptr(batchOpens.Add(-48*time.Hour)), &tutup)
	baru := a.newBatch("Baru", &batchOpens, &batchCloses)
	a.inviteTo("regular", lama, "bebas", "dipakai")
	a.setNow(batchOpens.Add(time.Hour))

	expectError(t, a.check("bebas"), http.StatusForbidden, CodeInviteExpired)
	a.login()
	list := a.inviteList()
	if acc := list.find("bebas"); acc.BatchName != "Lama" || acc.BatchID != lama {
		t.Fatalf("batch awal = %+v", acc)
	}
	if w := a.patchInvite(list.find("bebas").ID, map[string]string{"batch_id": baru}); w.Code != http.StatusNoContent {
		t.Fatalf("pindah batch = %d %s", w.Code, w.Body)
	}
	if w := a.check("bebas"); w.Code != http.StatusOK {
		t.Errorf("cek setelah pindah ke batch terbuka = %d %s", w.Code, w.Body)
	}

	// Nama yang sedang dipakai registrasi aktif tidak boleh pindah batch.
	a.env.Exec(t, `UPDATE invited_accounts SET batch_id = $1 WHERE account_key = 'dipakai'`, baru)
	reg := a.mustRegister(p("dina", "dipakai"))
	e := expectError(t, a.patchInvite(list.find("dipakai").ID, map[string]string{"batch_id": lama}), http.StatusConflict, CodeInviteInUse)
	if e.Error.Message != "Nama ini sedang dipakai registrasi aktif, jadi tidak bisa dipindah ke batch lain. Batalkan registrasinya dulu." {
		t.Errorf("pesan = %q", e.Error.Message)
	}
	expectError(t, a.patchInvite(list.find("bebas").ID, map[string]string{"batch_id": "bukan-uuid"}), http.StatusUnprocessableEntity, CodeValidation)
	a.cancel(reg.Code)
	if w := a.patchInvite(list.find("dipakai").ID, map[string]string{"batch_id": lama}); w.Code != http.StatusNoContent {
		t.Errorf("pindah setelah batal = %d %s", w.Code, w.Body)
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
	a.inviteTo("vip", id, "rani", "budi")
	a.mustRegister(p("rani", "rani"), p("tamu", "tamu"))

	type batchList struct {
		Batches []batchResponse `json:"batches"`
	}
	got := decode[batchList](t, a.send(http.MethodGet, "/api/admin/batches", nil))
	// Batch uji ikut terbentuk oleh mustRegister, urut terakhir karena dibuat paling akhir.
	if len(got.Batches) != 3 {
		t.Fatalf("batch = %+v", got.Batches)
	}
	g := got.Batches[0]
	if g.Name != "Gelombang 1" || g.State != "open" || g.ActiveNames != 2 || g.ActiveRegistrations != 1 ||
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

	// Tambah nama tanpa batch ditolak.
	e := expectError(t, a.send(http.MethodPost, "/api/admin/invites", map[string]any{"tier": "vip", "names": []string{"x"}}),
		http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "batch_id") != "Pilih batch untuk nama ini." {
		t.Errorf("tanpa batch = %+v", e.Error)
	}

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
