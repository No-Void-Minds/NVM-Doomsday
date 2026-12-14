//go:build integration

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var codePattern = regexp.MustCompile(`^NVM-DD-[A-HJKMNP-Z2-9]{6}$`)

func TestEvent_IsiBawaan(t *testing.T) {
	a := newAPI(t)
	w := a.send(http.MethodGet, "/api/event", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("event = %d, Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
	}
	body := w.Body.String()
	// Field yang belum diisi admin dikirim null, bukan string kosong, supaya frontend menampilkan "Menyusul".
	for _, f := range []string{"cinema_name", "address", "city", "studio", "gather_at", "show_at", "map_url"} {
		if !strings.Contains(body, `"`+f+`":null`) {
			t.Errorf("%s bukan null: %s", f, body)
		}
	}
	ev := decode[map[string]any](t, w)
	want := map[string]any{
		"title": "No Void Minds Doomsday", "film_title": "Avengers: Doomsday", "max_guests_vip": 3.0, "is_open": true,
	}
	for k, v := range want {
		if ev[k] != v {
			t.Errorf("%s = %v, mau %v", k, ev[k], v)
		}
	}
	// Tanpa batas kursi dan daftar tunggu.
	for _, gone := range []string{"capacity", "seats_left", "waitlisted_attendees"} {
		if _, ok := ev[gone]; ok {
			t.Errorf("%s masih dikirim: %s", gone, body)
		}
	}
}

func TestEvent_WaktuUTC(t *testing.T) {
	a := newAPI(t)
	a.env.Exec(t, `UPDATE event_config SET show_at = '2026-12-16 19:00+07', gather_at = '2026-12-16 18:15+07'`)
	ev := decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if ev["show_at"] != "2026-12-16T12:00:00Z" || ev["gather_at"] != "2026-12-16T11:15:00Z" {
		t.Errorf("waktu bukan UTC: show_at %v, gather_at %v", ev["show_at"], ev["gather_at"])
	}
}

// Pendaftaran umum (0020): username yang tidak ada di daftar mana pun tetap diterima sebagai Regular ('solo' di
// database dan API), tanpa tautan undangan. No HP disimpan 628..., username setelah CleanAccount, kunci setelah
// NormalizeAccount. Respons tidak berisi kode registrasi.
func TestRegistrasi_RegularTanpaDaftar201(t *testing.T) {
	a := newAPI(t)
	a.ensureTestBatch()
	body := newReg(person{FullName: "  Budi Santoso ", Email: " Budi@Email.COM ", AccountName: "https://www.tiktok.com/@Budi_NVM?lang=id", Phone: "+62 812-3456-7890"})
	w := a.register(body)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d %s", w.Code, w.Body)
	}
	res := decode[regResult](t, w)
	if res.Type != "solo" || res.Status != "confirmed" || strings.Join(res.Attendees, ",") != "Budi Santoso" {
		t.Errorf("hasil = %+v", res)
	}
	code := a.codeOf(body)
	if !codePattern.MatchString(code) {
		t.Fatalf("kode di database = %q", code)
	}
	expectNoCode(t, w, code)
	n := a.env.QueryInt(t, `SELECT count(*) FROM registrations r JOIN attendees x ON x.registration_id = r.id
		WHERE r.code = $1 AND r.type = 'solo' AND r.status = 'confirmed' AND r.consent_at IS NOT NULL
		AND r.invited_account_id IS NULL AND r.phone = '6281234567890'
		AND r.tiktok_username = '@Budi_NVM' AND r.tiktok_key = 'budi_nvm'
		AND x.email = 'budi@email.com' AND x.full_name = 'Budi Santoso' AND x.role = 'primary' AND x.position = 0`, code)
	if n != 1 {
		t.Errorf("baris di database tidak sesuai (%d)", n)
	}
	// Regular tidak boleh membawa tamu.
	e := expectError(t, a.register(newReg(p("rani", "rani"), p("tamu", "tamu"))), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees") != "Username TikTok ini tidak ada di daftar VIP, jadi pendaftaran hanya untuk kamu sendiri." {
		t.Errorf("Regular dengan tamu = %+v", e.Error)
	}
}

// expectNoCode: kode registrasi tidak boleh ada di respons publik, baik sebagai field maupun teks.
func expectNoCode(t *testing.T, w *httptest.ResponseRecorder, code string) {
	t.Helper()
	if _, ok := decode[map[string]any](t, w)["code"]; ok || strings.Contains(w.Body.String(), code) {
		t.Errorf("respons memuat kode registrasi: %s", w.Body)
	}
}

func TestRegistrasi_Idempotency201Lalu200(t *testing.T) {
	a := newAPI(t)
	a.ensureTestBatch()
	body := newReg(p("budi", "budi"))
	first := a.register(body)
	second := a.register(body)
	if first.Code != http.StatusCreated || second.Code != http.StatusOK {
		t.Fatalf("status = %d lalu %d, mau 201 lalu 200", first.Code, second.Code)
	}
	r1, r2 := decode[regResult](t, first), decode[regResult](t, second)
	if r1.Type != r2.Type || r1.Status != r2.Status {
		t.Errorf("kiriman ulang memberi hasil berbeda: %+v vs %+v", r1, r2)
	}
	expectNoCode(t, second, a.codeOf(body))
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 1 {
		t.Errorf("%d registrasi tersimpan, mau 1", n)
	}

	// Key yang sama tetap mengembalikan hasil lama walau pendaftaran sudah ditutup, supaya kiriman ulang
	// setelah sinyal putus tetap mendapat layar sukses.
	a.env.Exec(t, `UPDATE event_config SET is_open = false`)
	if w := a.register(body); w.Code != http.StatusOK || decode[regResult](t, w).Type != r1.Type {
		t.Errorf("kiriman ulang saat ditutup = %d %s", w.Code, w.Body)
	}
}

func TestRegistrasi_EmailUnik409(t *testing.T) {
	a := newAPI(t)
	a.mustRegister(person{FullName: "Budi", Email: "Budi@Email.com", AccountName: "budi"})

	e := expectError(t, a.register(newReg(person{FullName: "Budi Dua", Email: "budi@EMAIL.com", AccountName: "budi2"})),
		http.StatusConflict, CodeDuplicate)
	if fieldMessage(e, "attendees[0].email") != "Email ini sudah terdaftar." {
		t.Errorf("pesan kolom = %+v", e.Error.Fields)
	}

	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 1 {
		t.Errorf("%d registrasi tersimpan, mau 1", n)
	}
}

// Tamu cukup nama lengkap (migrasi 0014). Email dan nama akun dari formulir lama diabaikan, jadi email tamu yang
// sama dengan pendaftar lain tidak ditolak, dan tersimpan NULL.
func TestRegistrasi_TamuHanyaNama(t *testing.T) {
	a := newAPI(t)
	a.mustRegister(person{FullName: "Budi", Email: "budi@email.com", AccountName: "budi"})
	a.addVip("vipsatu")
	if w := a.register(newReg(p("sari", "vipsatu"), person{FullName: " Tamu Satu "}, person{FullName: "Tamu Dua", Email: "BUDI@email.com", AccountName: "lama"})); w.Code != http.StatusCreated {
		t.Fatalf("daftar = %d %s", w.Code, w.Body)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE role = 'guest' AND email IS NULL AND account_name IS NULL`); n != 2 {
		t.Errorf("%d tamu tanpa email dan nama akun, mau 2", n)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE full_name = 'Tamu Satu'`); n != 1 {
		t.Errorf("nama tamu tidak dipangkas")
	}
	expectError(t, a.register(newReg(p("tono", "vipsatu"), person{FullName: "  "})), http.StatusUnprocessableEntity, CodeValidation)
	// Pendaftar utama tetap wajib email dan nama akun di database.
	if err := a.env.ExecErr(`UPDATE attendees SET email = NULL WHERE role = 'primary'`); err == nil ||
		!strings.Contains(err.Error(), "attendees_primary_email_account") {
		t.Errorf("email pendaftar NULL: %v", err)
	}
}

func TestRegistrasi_BatalMembebaskanEmail(t *testing.T) {
	a := newAPI(t)
	first := a.mustRegister(p("budi", "budi"))
	a.cancel(first.Code)
	again := a.register(newReg(p("budi", "budi")))
	if again.Code != http.StatusCreated {
		t.Fatalf("daftar ulang setelah batal = %d %s", again.Code, again.Body)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE email = 'budi@email.com' AND is_active`); n != 1 {
		t.Errorf("%d peserta aktif dengan email itu, mau 1", n)
	}
}

func TestRegistrasi_Ditutup409(t *testing.T) {
	a := newAPI(t)
	a.env.Exec(t, `UPDATE event_config SET is_open = false`)
	e := expectError(t, a.register(newReg(p("budi", "budi"))), http.StatusConflict, CodeClosed)
	if e.Error.Message != "Pendaftaran sudah ditutup." {
		t.Errorf("pesan = %q", e.Error.Message)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("%d registrasi tersimpan saat ditutup", n)
	}
}

func TestRegistrasi_Honeypot(t *testing.T) {
	a := newAPI(t)
	body := newReg(p("budi", "budi"))
	body.Website = "http://spam.example"
	e := expectError(t, a.register(body), http.StatusUnprocessableEntity, CodeValidation)
	if len(e.Error.Fields) != 1 || e.Error.Fields[0].Message != "Pendaftaran tidak bisa diproses." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); n != 0 {
		t.Errorf("isian bot tersimpan")
	}
}

func TestRegistrasi_TipeDitentukanServer(t *testing.T) {
	a := newAPI(t)
	a.addVip("UjiVIP")

	// Nama ternormalisasi cocok dengan daftar VIP.
	res := a.mustRegister(person{FullName: "Vina", Email: "vina@email.com", AccountName: " @ujivip "}, p("tamu1", "tamu1"))
	if res.Type != "vip" || len(res.Attendees) != 2 {
		t.Errorf("hasil = %+v", res)
	}

	// Field type dari browser diabaikan: tipe mengikuti tier nama di daftar.
	a.addRegular("lainnya", "bukanvip")
	body := `{"type":"vip","attendees":[{"full_name":"Lain","email":"lain@email.com","account_name":"lainnya","phone":"081234567890","size":"M"}],"consent":true,"idempotency_key":"` + newReg().IdempotencyKey + `"}`
	if w := a.send(http.MethodPost, "/api/registrations", body); w.Code != http.StatusCreated || decode[regResult](t, w).Type != "solo" {
		t.Errorf("type dari browser dipakai: %d %s", w.Code, w.Body)
	}

	// Nama Regular membawa tamu: 422, tidak ada yang tersimpan.
	e := expectError(t, a.register(newReg(p("reguler", "bukanvip"), p("tamu2", "tamu2"))), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees") != "Username TikTok ini tidak ada di daftar VIP, jadi pendaftaran hanya untuk kamu sendiri." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM attendees WHERE email = 'reguler@email.com'`); n != 0 {
		t.Error("pendaftaran Regular dengan tamu tersimpan")
	}
}

func TestRegistrasi_BatasTamuVIP(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipa", "vipb", "vipc")
	a.env.Exec(t, `UPDATE event_config SET max_guests_vip = 2`)

	e := expectError(t, a.register(newReg(p("a0", "vipa"), p("a1", "x"), p("a2", "x"), p("a3", "x"))), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees") != "Kamu boleh membawa sampai 2 tamu." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
	if res := a.mustRegister(p("b0", "vipb"), p("b1", "x"), p("b2", "x")); res.Type != "vip" {
		t.Errorf("VIP dua tamu = %+v", res)
	}
	// VIP boleh datang tanpa tamu (keputusan Sprint 9).
	if res := a.mustRegister(p("c0", "vipc")); res.Type != "vip" {
		t.Errorf("VIP tanpa tamu = %+v", res)
	}
	// Batas mutlak 3 tamu dicek sebelum database.
	e = expectError(t, a.register(newReg(p("d0", "vipa"), p("d1", "x"), p("d2", "x"), p("d3", "x"), p("d4", "x"))), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees") != "Maksimal 3 tamu." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
}

// Tanpa batas kursi: setiap registrasi langsung terkonfirmasi, berapa pun jumlahnya.
func TestRegistrasi_SelaluTerkonfirmasi(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipa", "vipb")
	for _, r := range []regResult{
		a.mustRegister(p("r1", "r1")),
		a.mustRegister(p("a0", "vipa"), p("a1", "x"), p("a2", "x"), p("a3", "x")),
		a.mustRegister(p("b0", "vipb"), p("b1", "x")),
		a.mustRegister(p("r2", "r2")),
	} {
		if r.Status != "confirmed" {
			t.Errorf("registrasi %s = %s", r.Code, r.Status)
		}
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE status = 'waitlisted'`); n != 0 {
		t.Errorf("%d registrasi masuk daftar tunggu", n)
	}
}

// Satu username TikTok hanya untuk satu registrasi aktif, ada di daftar atau tidak. Penulisan lain dengan kunci
// sama (huruf besar, @, link profil) ikut ditolak. Setelah batal, username bebas lagi.
func TestRegistrasi_UsernameSekaliPakai(t *testing.T) {
	a := newAPI(t)
	first := a.mustRegister(p("rani", "ujireguler"))
	for _, typed := range []string{" @UjiReguler", "tiktok.com/@ujireguler"} {
		e := expectError(t, a.register(newReg(p("lain", typed))), http.StatusConflict, CodeDuplicate)
		if e.Error.Message != "Username TikTok ini sudah terdaftar." || fieldMessage(e, "attendees[0].account_name") != e.Error.Message {
			t.Errorf("%q = %+v", typed, e.Error)
		}
	}
	a.cancel(first.Code)
	if r := a.mustRegister(p("lain", "ujireguler")); r.Type != "solo" {
		t.Errorf("daftar setelah batal = %+v", r)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE tiktok_key = 'ujireguler'`); n != 2 {
		t.Errorf("%d registrasi dengan kunci itu, mau 2 (satu batal)", n)
	}
	// Index unik di database menjaga jalur lain, kecuali registrasi yang batal.
	a.mustRegister(p("satu", "satu"))
	if err := a.env.ExecErr(`UPDATE registrations SET tiktok_key = 'ujireguler' WHERE tiktok_key = 'satu'`); err == nil ||
		!strings.Contains(err.Error(), "registrations_tiktok_key_active_key") {
		t.Errorf("kunci ganda lewat database: %v", err)
	}
}

func TestRegistrasi_NamaVIPSekaliPakai(t *testing.T) {
	a := newAPI(t)
	a.addVip("ujivip")
	first := a.mustRegister(p("vina", "ujivip"), p("tamu", "tamu"))
	if first.Type != "vip" {
		t.Fatalf("pendaftaran pertama = %+v", first)
	}
	e := expectError(t, a.register(newReg(p("lain", " ujivip"))), http.StatusConflict, CodeDuplicate)
	if fieldMessage(e, "attendees[0].account_name") != "Username TikTok ini sudah terdaftar." {
		t.Errorf("daftar kedua = %+v", e.Error)
	}

	a.cancel(first.Code)
	if w := a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "ujivip"}); w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != "vip" {
		t.Errorf("cek setelah batal = %d %s", w.Code, w.Body)
	}
	if r := a.mustRegister(p("lain", "ujivip")); r.Type != "vip" {
		t.Errorf("daftar setelah batal = %+v", r)
	}
}

func TestRegistrasi_RateLimit(t *testing.T) {
	a := newAPI(t)
	ip := fromIP("192.0.2.10:1234")
	for i := 1; i <= 10; i++ {
		if w := a.send(http.MethodPost, "/api/registrations", `{}`, ip); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("kiriman %d = %d", i, w.Code)
		}
	}
	w := a.send(http.MethodPost, "/api/registrations", newReg(p("budi", "budi")), ip)
	expectError(t, w, http.StatusTooManyRequests, CodeRateLimited)
	if w.Header().Get("Retry-After") == "" {
		t.Error("tanpa Retry-After")
	}
	// IP lain tidak terpengaruh.
	a.ensureTestBatch()
	if w := a.register(newReg(p("sari", "sari"))); w.Code != http.StatusCreated {
		t.Errorf("IP lain = %d", w.Code)
	}
}

func TestAccountCheck(t *testing.T) {
	a := newAPI(t)
	a.addVip("UjiVIP")
	a.addRegular("UjiReguler")
	a.env.Exec(t, `UPDATE event_config SET max_guests_vip = 2`)

	// Tier dari daftar, dan batas tamu hanya untuk VIP. Nama di luar daftar juga Regular, bukan error.
	cases := map[string]string{"ujivip": "vip", " @UjiVIP ": "vip", "@@ujivip": "vip", "tiktok.com/@UjiVIP": "vip",
		"ujireguler": "regular", "@UJIREGULER": "regular", "orang_asing": "regular"}
	for in, want := range cases {
		w := a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": in})
		got := decode[map[string]any](t, w)
		if w.Code != http.StatusOK || got["tier"] != want {
			t.Errorf("%q = %d %s, mau %s", in, w.Code, w.Body, want)
		}
		if mg, ok := got["max_guests"]; (want == "vip") != ok || (ok && mg != float64(2)) {
			t.Errorf("%q max_guests = %v (ada %v)", in, mg, ok)
		}
		if _, ok := got["type"]; ok {
			t.Errorf("%q masih mengirim type: %s", in, w.Body)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%q tanpa no-store", in)
		}
	}

	for _, in := range []string{"", "  ", "@", "@@", strings.Repeat("a", 51)} {
		expectError(t, a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": in}), http.StatusUnprocessableEntity, CodeValidation)
	}
	if w := a.send(http.MethodPost, "/api/account-check", "account_name=budi", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("bukan JSON = %d", w.Code)
	}
}

func TestAccountCheck_RateLimit(t *testing.T) {
	a := newAPI(t)
	a.ensureTestBatch()
	ip := fromIP("192.0.2.20:1234")
	// Dibatasi supaya daftar VIP tidak bisa ditebak dengan mencoba nama satu per satu.
	for i := 1; i <= 20; i++ {
		if w := a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "budi"}, ip); w.Code != http.StatusOK {
			t.Fatalf("cek %d = %d", i, w.Code)
		}
	}
	expectError(t, a.send(http.MethodPost, "/api/account-check", map[string]string{"account_name": "budi"}, ip), http.StatusTooManyRequests, CodeRateLimited)
}
