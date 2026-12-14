//go:build integration

package httpapi

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

type summaryBody struct {
	ConfirmedAttendees     int64 `json:"confirmed_attendees"`
	RegularRegistrations   int64 `json:"regular_registrations"`
	VipRegistrations       int64 `json:"vip_registrations"`
	CancelledRegistrations int64 `json:"cancelled_registrations"`
}

func (a *api) summary() summaryBody {
	a.t.Helper()
	w := a.send(http.MethodGet, "/api/admin/summary", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		a.t.Fatalf("summary = %d, Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
	}
	return decode[summaryBody](a.t, w)
}

func TestAdmin_SummaryCocokDenganDatabase(t *testing.T) {
	a := newAPI(t)
	if w := a.send(http.MethodGet, "/api/admin/summary", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa cookie = %d", w.Code)
	}
	a.login()
	if s := a.summary(); s != (summaryBody{}) {
		t.Errorf("rekap kosong = %+v", s)
	}
	// Tanpa kapasitas dan daftar tunggu di respons.
	body := a.send(http.MethodGet, "/api/admin/summary", nil).Body.String()
	for _, gone := range []string{"capacity", "waitlist"} {
		if strings.Contains(body, gone) {
			t.Errorf("ringkasan masih memuat %s: %s", gone, body)
		}
	}

	// VIP 2 orang, VIP 1 orang yang lalu batal, dan dua Regular.
	a.addVip("vipa", "vipb")
	a.mustRegister(p("a0", "vipa"), p("a1", "x"))
	b := a.mustRegister(p("b0", "vipb"))
	a.cancel(b.Code)
	a.mustRegister(p("c0", "c0"))
	a.mustRegister(p("d0", "d0"))

	got := a.summary()
	want := summaryBody{ConfirmedAttendees: 4, RegularRegistrations: 2, VipRegistrations: 1, CancelledRegistrations: 1}
	if got != want {
		t.Errorf("rekap = %+v, mau %+v", got, want)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees x JOIN registrations r ON r.id = x.registration_id WHERE r.status = 'confirmed'`); n != got.ConfirmedAttendees {
		t.Errorf("database %d peserta terkonfirmasi, rekap %d", n, got.ConfirmedAttendees)
	}
}

// Urutan daftar: A (Regular), B (VIP 2 orang, lalu batal), C (Regular). Ekspor urut waktu daftar saja.
// Kode tiga registrasi, urut waktu daftar. Registrasi citra meniru data lama dari sebelum migrasi 0020 (tanpa No HP).
func exportScenario(a *api) []string {
	a.addVip("vipb")
	r1 := a.mustRegister(person{FullName: "=1+1", Email: "a@email.com", AccountName: "@uji2"})
	b := a.mustRegister(p("bayu", "vipb"), p("bella", "x"))
	c := a.mustRegister(p("citra", "c"))
	a.cancel(b.Code)
	a.env.Exec(a.t, `UPDATE registrations SET phone = NULL WHERE code = $1`, c.Code)
	return []string{r1.Code, b.Code, c.Code}
}

var fileNamePattern = regexp.MustCompile(`^attachment; filename="nvm-doomsday-peserta-\d{8}-\d{4}\.(csv|xlsx)"$`)

func TestAdmin_EksporCSV(t *testing.T) {
	a := newAPI(t)
	if w := a.send(http.MethodGet, "/api/admin/export?format=csv", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa cookie = %d", w.Code)
	}
	a.login()
	for _, f := range []string{"", "pdf", "CSV"} {
		expectError(t, a.send(http.MethodGet, "/api/admin/export?format="+f, nil), http.StatusUnprocessableEntity, CodeValidation)
	}

	codes := exportScenario(a)
	w := a.send(http.MethodGet, "/api/admin/export?format=csv", nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/csv; charset=utf-8" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("csv = %d, %q, %q", w.Code, w.Header().Get("Content-Type"), w.Header().Get("Cache-Control"))
	}
	if cd := w.Header().Get("Content-Disposition"); !fileNamePattern.MatchString(cd) {
		t.Errorf("Content-Disposition = %q", cd)
	}
	raw := w.Body.Bytes()
	if !bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) || !bytes.Contains(raw, []byte("\r\n")) {
		t.Fatal("tanpa BOM atau CRLF")
	}
	records, err := csv.NewReader(bytes.NewReader(raw[3:])).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(records[0], "|"), "tunggu") {
		t.Errorf("judul kolom masih memuat daftar tunggu: %v", records[0])
	}

	if h := records[0]; h[0] != "Kode registrasi" || h[11] != "No HP" || h[12] != "Username TikTok" || h[13] != "Kode dibuka" {
		t.Errorf("judul kolom = %v", h)
	}
	// Kode tetap ada di export. No HP dan username milik pendaftar utama, ikut di baris tamunya.
	type line struct{ code, status, typ, role, primary, name, account, phone, tiktok string }
	want := []line{
		{codes[0], "Terkonfirmasi", "Regular", "Pendaftar", "'=1+1", "'=1+1", "'@uji2", "6281234567890", "'@uji2"},
		{codes[1], "Batal", "VIP", "Pendaftar", "bayu", "bayu", "vipb", "6281234567890", "vipb"},
		{codes[1], "Batal", "VIP", "Tamu", "bayu", "bella", "", "6281234567890", "vipb"}, // Nama akun tamu NULL sejak migrasi 0014.
		{codes[2], "Terkonfirmasi", "Regular", "Pendaftar", "citra", "citra", "c", "", "c"},
	}
	if len(records) != len(want)+1 {
		t.Fatalf("%d baris, mau %d: %v", len(records)-1, len(want), records)
	}
	for i, wl := range want {
		r := records[i+1]
		got := line{r[0], r[1], r[2], r[3], r[4], r[5], r[8], r[11], r[12]}
		if got != wl {
			t.Errorf("baris %d = %+v, mau %+v", i+1, got, wl)
		}
	}
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$`).MatchString(records[1][9]) {
		t.Errorf("waktu daftar = %q", records[1][9])
	}
}

func TestAdmin_EksporXLSX(t *testing.T) {
	a := newAPI(t)
	a.login()
	exportScenario(a)
	w := a.send(http.MethodGet, "/api/admin/export?format=xlsx", nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("xlsx = %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if cd := w.Header().Get("Content-Disposition"); !fileNamePattern.MatchString(cd) || !strings.HasSuffix(cd, `.xlsx"`) {
		t.Errorf("Content-Disposition = %q", cd)
	}
	f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := f.GetRows("Peserta")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("%d baris, mau 5", len(rows))
	}
	if !codePattern.MatchString(rows[1][0]) || rows[1][11] != "6281234567890" || rows[1][12] != "@uji2" {
		t.Errorf("kode, No HP, username = %v", rows[1])
	}
	if rows[1][5] != "=1+1" || rows[1][8] != "@uji2" {
		t.Errorf("isian rumus diubah: %q %q", rows[1][5], rows[1][8])
	}
	if formula, _ := f.GetCellFormula("Peserta", "F2"); formula != "" {
		t.Errorf("=1+1 tersimpan sebagai rumus %q", formula)
	}
}

// Tabel registrasi di Rekap: satu baris per registrasi, dengan kode, No HP, dan username. Hanya untuk admin.
func TestAdmin_DaftarRegistrasi(t *testing.T) {
	a := newAPI(t)
	expectError(t, a.send(http.MethodGet, "/api/admin/registrations", nil), http.StatusUnauthorized, CodeUnauthorized)
	a.login()
	codes := exportScenario(a)
	w := a.send(http.MethodGet, "/api/admin/registrations", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("daftar = %d %s", w.Code, w.Body)
	}
	got := decode[struct {
		Registrations []adminRegistration `json:"registrations"`
	}](t, w).Registrations
	if len(got) != 3 {
		t.Fatalf("%d registrasi, mau 3: %+v", len(got), got)
	}
	// Terbaru di atas.
	if got[0].Code != codes[2] || got[2].Code != codes[0] {
		t.Errorf("urutan = %s %s %s, mau %v terbalik", got[0].Code, got[1].Code, got[2].Code, codes)
	}
	b := got[1]
	if b.Code != codes[1] || b.Type != "vip" || b.Status != "cancelled" || b.FullName != "bayu" || b.Email != "bayu@email.com" ||
		b.Phone != "6281234567890" || b.TiktokUsername != "vipb" || b.Guests != 1 {
		t.Errorf("registrasi VIP = %+v", b)
	}
	if c := got[0]; c.Code != codes[2] || c.Phone != "" || c.Guests != 0 || c.CodeReleasedAt != nil || c.ID == "" {
		t.Errorf("registrasi lama = %+v", c)
	}
}

func TestAdmin_EksporKosongBerisiJudul(t *testing.T) {
	a := newAPI(t)
	a.login()
	w := a.send(http.MethodGet, "/api/admin/export?format=csv", nil)
	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(w.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}))).ReadAll()
	if err != nil || len(records) != 1 || records[0][0] != "Kode registrasi" {
		t.Errorf("csv kosong = %v %v", records, err)
	}
	w = a.send(http.MethodGet, "/api/admin/export?format=xlsx", nil)
	f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if rows, _ := f.GetRows("Peserta"); len(rows) != 1 {
		t.Errorf("xlsx kosong = %v", rows)
	}
}

type inviteList struct {
	Accounts []inviteAccountResponse `json:"accounts"`
}

func (a *api) inviteList() inviteList {
	a.t.Helper()
	w := a.send(http.MethodGet, "/api/admin/invites", nil)
	if w.Code != http.StatusOK {
		a.t.Fatalf("daftar undangan = %d %s", w.Code, w.Body)
	}
	return decode[inviteList](a.t, w)
}

func (l inviteList) find(name string) *inviteAccountResponse {
	for i := range l.Accounts {
		if l.Accounts[i].AccountName == name {
			return &l.Accounts[i]
		}
	}
	return nil
}

func (a *api) patchInvite(id string, body any) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(http.MethodPatch, "/api/admin/invites/"+id, body)
}

func TestAdminInvites_Tanpa401(t *testing.T) {
	a := newAPI(t)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/invites"},
		{http.MethodPost, "/api/admin/invites"},
		{http.MethodPatch, "/api/admin/invites/" + uuid.NewString()},
	} {
		expectError(t, a.send(c.method, c.path, map[string]any{"tier": "vip", "names": []string{"budi"}, "is_active": false}), http.StatusUnauthorized, CodeUnauthorized)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM invited_accounts`); n != 0 {
		t.Errorf("nama undangan tersimpan tanpa login")
	}
}

func TestAdminInvites_TambahDanTempel(t *testing.T) {
	a := newAPI(t)
	a.login()
	if l := a.inviteList(); len(l.Accounts) != 0 {
		t.Fatalf("daftar awal = %+v", l)
	}
	a.invite("vip", "satu")

	// Tempelan 7 baris: 3 ditambah, @ dan 51 karakter ditolak, duplikat dan baris kosong dilewati.
	paste := []string{"ujiregular1", " @UjiRegular2 ", "@", strings.Repeat("a", 51), "UJIREGULAR1", "", "ujiregular3"}
	rep := a.invite("regular", paste...)
	if strings.Join(rep.Added, ",") != "ujiregular1,@UjiRegular2,ujiregular3" || len(rep.Existing) != 0 || len(rep.Reactivated) != 0 {
		t.Errorf("laporan = %+v", rep)
	}
	if len(rep.Rejected) != 2 || rep.Rejected[0].AccountName != "@" || rep.Rejected[0].Message != registration.MsgAccountNoKey ||
		rep.Rejected[1].Message != "Nama akun maksimal 50 karakter." {
		t.Errorf("ditolak = %+v", rep.Rejected)
	}

	// Nama yang sudah ada di daftar yang sama dilaporkan, tidak digandakan.
	if rep := a.invite("vip", "SATU"); strings.Join(rep.Existing, ",") != "satu" {
		t.Errorf("nama yang sudah ada = %+v", rep)
	}
	// Nama yang ada di daftar lain disebut daftarnya, bukan error umum, dan tidak ikut pindah.
	rep = a.invite("regular", "satu", "baru")
	if len(rep.Rejected) != 1 || rep.Rejected[0].Message != "Sudah ada di daftar VIP." || strings.Join(rep.Added, ",") != "baru" {
		t.Errorf("nama di daftar VIP ditambah ke Regular = %+v", rep)
	}
	rep = a.invite("vip", "ujiregular1")
	if len(rep.Rejected) != 1 || rep.Rejected[0].Message != "Sudah ada di daftar Regular." {
		t.Errorf("nama di daftar Regular ditambah ke VIP = %+v", rep)
	}

	l := a.inviteList()
	if acc := l.find("satu"); acc == nil || acc.Tier != "vip" {
		t.Errorf("satu = %+v", acc)
	}
	if acc := l.find("@UjiRegular2"); acc == nil || acc.Tier != "regular" || !acc.IsActive || acc.RegistrationCode != nil {
		t.Errorf("nama tempelan = %+v", acc)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM invited_accounts`); n != 5 {
		t.Errorf("%d nama tersimpan, mau 5", n)
	}

	for _, body := range []any{
		map[string]any{"tier": "vip", "names": []string{}},
		map[string]any{"tier": "vip", "names": []string{"", "  "}},
	} {
		e := expectError(t, a.send(http.MethodPost, "/api/admin/invites", body), http.StatusUnprocessableEntity, CodeValidation)
		if fieldMessage(e, "names") != "Isi minimal satu nama akun." {
			t.Errorf("%v = %+v", body, e.Error)
		}
	}
	for _, body := range []any{map[string]any{"names": []string{"x"}}, map[string]any{"tier": "solo", "names": []string{"x"}}} {
		e := expectError(t, a.send(http.MethodPost, "/api/admin/invites", body), http.StatusUnprocessableEntity, CodeValidation)
		if fieldMessage(e, "tier") != "Pilih daftar Regular atau VIP." {
			t.Errorf("%v = %+v", body, e.Error)
		}
	}
	many := make([]string, 501)
	for i := range many {
		many[i] = "nama" + uuid.NewString()[:8]
	}
	e := expectError(t, a.send(http.MethodPost, "/api/admin/invites", map[string]any{"tier": "vip", "names": many}), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "names") != "Maksimal 500 nama sekali tambah. Bagi jadi beberapa kali." {
		t.Errorf("501 nama = %+v", e.Error)
	}
	if w := a.send(http.MethodPost, "/api/admin/invites", "names=budi", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("bukan JSON = %d", w.Code)
	}
}

// Satu baris aneh dari Excel tidak boleh menggagalkan nama lain (keputusan Sprint 9).
func TestAdminInvites_BarisAnehTidakMenggagalkanTempelan(t *testing.T) {
	a := newAPI(t)
	a.login()
	a.invite("vip", "@ @budi", "sari")
	if a.inviteList().find("sari") == nil {
		t.Error("sari tidak ikut tersimpan")
	}
}

// Nama tampilan TikTok: tampil seperti diketik tim, dicocokkan lewat kunci huruf, angka, titik, dan garis bawah.
func TestAdminInvites_NamaTampilan(t *testing.T) {
	a := newAPI(t)
	a.login()
	if rep := a.invite("vip", "NVM Pixar"); strings.Join(rep.Added, ",") != "NVM Pixar" {
		t.Fatalf("tambah = %+v", rep)
	}
	if rep := a.invite("vip", " nvm   PIXAR "); strings.Join(rep.Existing, ",") != "NVM Pixar" || len(rep.Added) != 0 {
		t.Errorf("nama sama beda spasi dan huruf = %+v", rep)
	}
	if a.inviteList().find("NVM Pixar") == nil {
		t.Error("nama tidak tampil seperti diketik")
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM invited_accounts WHERE account_key = 'nvmpixar'`); n != 1 {
		t.Errorf("%d kunci 'nvmpixar', mau 1", n)
	}
	a.ensureTestBatch()
	w := a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "Nvm  pixar"})
	if w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != "vip" {
		t.Errorf("account-check = %d %s", w.Code, w.Body)
	}
	// CHECK migrasi 0016 menolak kunci berspasi atau bersimbol dari jalur lain.
	if err := a.env.ExecErr(`UPDATE invited_accounts SET account_key = 'nvm pixar'`); err == nil ||
		!strings.Contains(err.Error(), "invited_accounts_account_key_check") {
		t.Errorf("kunci spasi ganda: %v", err)
	}
}

// Nama berbeda dengan kunci sama ditolak dan nama yang bentrok disebut, baik dengan daftar maupun di tempelan.
func TestAdminInvites_KunciBentrok(t *testing.T) {
	a := newAPI(t)
	a.login()
	a.invite("vip", "AREZ  store°")
	rep := a.invite("regular", "@arez store", "Toko 1", "Toko1 🔥")
	if len(rep.Rejected) != 2 ||
		rep.Rejected[0].AccountName != "@arez store" || !strings.Contains(rep.Rejected[0].Message, `"AREZ  store°"`) ||
		rep.Rejected[1].AccountName != "Toko1 🔥" || !strings.Contains(rep.Rejected[1].Message, `"Toko 1"`) ||
		strings.Join(rep.Added, ",") != "Toko 1" {
		t.Errorf("laporan = %+v", rep)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM invited_accounts`); n != 2 {
		t.Errorf("%d nama tersimpan, mau 2", n)
	}
	// Semua bentuk penulisan cocok dengan nama yang sama saat cek nama akun.
	a.ensureTestBatch()
	for _, typed := range []string{"arez store", "@AREZstore", "𝓐𝓡𝓔𝓩 store", "🅰🆁🅴🆉 store", "ＡＲＥＺ store"} {
		w := a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": typed})
		if w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != "vip" {
			t.Errorf("%q: account-check = %d %s", typed, w.Code, w.Body)
		}
	}
}

func TestAdminInvites_NonaktifkanDanAktifkanLagi(t *testing.T) {
	a := newAPI(t)
	a.login()
	a.addVip("dipakai", "kosong")
	reg := a.mustRegister(p("vina", "dipakai"))
	l := a.inviteList()
	used, free := l.find("dipakai"), l.find("kosong")
	if used.RegistrationCode == nil || *used.RegistrationCode != reg.Code || free.RegistrationCode != nil {
		t.Fatalf("status pemakaian = %+v %+v", used, free)
	}

	for _, acc := range []*inviteAccountResponse{used, free} {
		if w := a.patchInvite(acc.ID, map[string]bool{"is_active": false}); w.Code != http.StatusNoContent {
			t.Fatalf("nonaktifkan %s = %d %s", acc.AccountName, w.Code, w.Body)
		}
	}
	l = a.inviteList()
	// Registrasi yang sudah memakai nama tetap berlaku dan kodenya tetap terlihat (keputusan Sprint 9).
	if acc := l.find("dipakai"); acc.IsActive || acc.RegistrationCode == nil || *acc.RegistrationCode != reg.Code {
		t.Errorf("nama dipakai setelah nonaktif = %+v", acc)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE code = $1 AND type = 'vip' AND status = 'confirmed'`, reg.Code); n != 1 {
		t.Error("registrasi ikut berubah saat namanya dinonaktifkan")
	}
	// Nama nonaktif sama dengan tidak diundang: tetap boleh mendaftar, tapi sebagai Regular.
	if got := decode[map[string]any](t, a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "kosong"})); got["tier"] != "regular" {
		t.Errorf("nama nonaktif terbaca %v", got)
	}

	// Menambah nama yang dinonaktifkan berarti mengaktifkannya lagi.
	if rep := a.invite("vip", "KOSONG"); strings.Join(rep.Reactivated, ",") != "kosong" {
		t.Errorf("tambah ulang = %+v", rep)
	}
	if w := a.patchInvite(used.ID, map[string]bool{"is_active": true}); w.Code != http.StatusNoContent {
		t.Errorf("aktifkan lagi = %d", w.Code)
	}
	if acc := a.inviteList().find("dipakai"); !acc.IsActive {
		t.Errorf("nama tidak aktif lagi: %+v", acc)
	}
	if got := decode[map[string]any](t, a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "kosong"})); got["tier"] != "vip" {
		t.Errorf("nama yang diaktifkan lagi terbaca %v", got)
	}

	expectError(t, a.patchInvite("bukan-uuid", map[string]bool{"is_active": false}), http.StatusNotFound, CodeNotFound)
	expectError(t, a.patchInvite(uuid.NewString(), map[string]bool{"is_active": false}), http.StatusNotFound, CodeNotFound)
	for _, body := range []string{`{}`, `{"is_active":"tidak"}`, `{"is_active":null}`, `bukan json`, `{"is_active":true,"tier":"vip"}`} {
		e := expectError(t, a.patchInvite(used.ID, body), http.StatusUnprocessableEntity, CodeValidation)
		if fieldMessage(e, "is_active") != "Pilih aktif, nonaktif, atau pindah daftar." {
			t.Errorf("%s = %+v", body, e.Error)
		}
	}
}

func TestAdminInvites_PindahTier(t *testing.T) {
	a := newAPI(t)
	a.login()
	a.addRegular("reguler", "dipakai")
	reg := a.mustRegister(p("dina", "dipakai"))
	l := a.inviteList()
	free, used := l.find("reguler"), l.find("dipakai")

	// Nama bebas pindah ke VIP, dan account-check langsung membaca tier barunya.
	if w := a.patchInvite(free.ID, map[string]string{"tier": "vip"}); w.Code != http.StatusNoContent {
		t.Fatalf("pindah ke VIP = %d %s", w.Code, w.Body)
	}
	if acc := a.inviteList().find("reguler"); acc.Tier != "vip" {
		t.Errorf("tier setelah pindah = %+v", acc)
	}
	got := decode[map[string]any](t, a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "reguler"}))
	if got["tier"] != "vip" || got["max_guests"] != float64(3) {
		t.Errorf("account-check setelah pindah = %v", got)
	}

	// Pindah ke daftar yang sama, dan nama yang sedang dipakai registrasi aktif, ditolak dengan pesan jelas.
	expectError(t, a.patchInvite(free.ID, map[string]string{"tier": "vip"}), http.StatusConflict, CodeValidation)
	e := expectError(t, a.patchInvite(used.ID, map[string]string{"tier": "vip"}), http.StatusConflict, CodeInviteInUse)
	if e.Error.Message != "Nama ini sedang dipakai registrasi aktif, jadi tidak bisa dipindah. Batalkan registrasinya dulu." {
		t.Errorf("pesan = %q", e.Error.Message)
	}
	if acc := a.inviteList().find("dipakai"); acc.Tier != "regular" {
		t.Errorf("nama dipakai ikut pindah: %+v", acc)
	}
	e = expectError(t, a.patchInvite(used.ID, map[string]string{"tier": "solo"}), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "tier") != "Pilih daftar Regular atau VIP." {
		t.Errorf("tier tidak dikenal = %+v", e.Error)
	}

	// Setelah registrasinya batal, nama itu bisa dipindah.
	a.cancel(reg.Code)
	if w := a.patchInvite(used.ID, map[string]string{"tier": "vip"}); w.Code != http.StatusNoContent {
		t.Errorf("pindah setelah batal = %d %s", w.Code, w.Body)
	}
}

func TestAdmin_SesiDanKeluar(t *testing.T) {
	a := newAPI(t)
	a.login()
	if w := a.send(http.MethodGet, "/api/admin/session", nil); w.Code != http.StatusNoContent {
		t.Fatalf("sesi = %d", w.Code)
	}
	w := a.send(http.MethodPost, "/api/admin/logout", nil)
	cleared := w.Result().Cookies()
	if w.Code != http.StatusNoContent || len(cleared) != 1 || cleared[0].Value != "" || cleared[0].MaxAge >= 0 {
		t.Fatalf("logout = %d %+v", w.Code, cleared)
	}
	a.cookie = nil
	expectError(t, a.send(http.MethodGet, "/api/admin/summary", nil), http.StatusUnauthorized, CodeUnauthorized)
}
