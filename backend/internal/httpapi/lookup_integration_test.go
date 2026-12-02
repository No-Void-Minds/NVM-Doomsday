//go:build integration

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

func (a *api) lookup(account, email string, opts ...reqOpt) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(http.MethodPost, "/api/registrations/lookup",
		map[string]string{"account_name": account, "email": email}, opts...)
}

func expectNoMatch(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	e := expectError(t, w, http.StatusNotFound, CodeNotFound)
	if e.Error.Message != registration.MsgNoMatch || len(e.Error.Fields) != 0 {
		t.Errorf("pesan = %+v", e.Error)
	}
}

func TestLookup_CocokBalasanSamaDenganDaftar(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	reg := a.mustRegister(p("vina", "@VipKu"), p("tono", "tono"))

	w := a.lookup("vipku", "vina@email.com")
	if w.Code != http.StatusOK {
		t.Fatalf("lookup = %d %s", w.Code, w.Body)
	}
	got := decode[regResult](t, w)
	if got.Code != reg.Code || got.Type != reg.Type || got.Status != reg.Status ||
		got.WaitlistPosition != nil || !slices.Equal(got.Attendees, reg.Attendees) {
		t.Errorf("lookup = %+v, daftar = %+v", got, reg)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("tanpa no-store")
	}

	// Normalisasi sama dengan pendaftaran: @, spasi, dan huruf besar.
	if w := a.lookup("  @VIPKU ", "  VINA@Email.COM "); w.Code != http.StatusOK {
		t.Errorf("normalisasi = %d %s", w.Code, w.Body)
	}
}

func TestLookup_DaftarTungguMembawaNomor(t *testing.T) {
	a := newAPI(t)
	a.env.Exec(t, `UPDATE event_config SET capacity = 1`)
	a.mustRegister(p("andi", "andi"))
	reg := a.mustRegister(p("budi", "budi"))
	got := decode[regResult](t, a.lookup("budi", "budi@email.com"))
	if got.Status != "waitlisted" || got.WaitlistPosition == nil || *got.WaitlistPosition != 1 ||
		got.Code != reg.Code {
		t.Errorf("lookup = %+v", got)
	}
}

func TestLookup_TidakCocokSatuPesan(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipku")
	a.mustRegister(p("vina", "vipku"), p("tono", "tono"))
	batal := a.mustRegister(p("budi", "budi"))
	a.cancel(batal.Code)

	cases := map[string][2]string{
		"email salah":         {"vipku", "salah@email.com"},
		"nama salah":          {"orang_lain", "vina@email.com"},
		"registrasi batal":    {"budi", "budi@email.com"},
		"email tamu":          {"tono", "tono@email.com"},
		"nama VIP email tamu": {"vipku", "tono@email.com"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			expectNoMatch(t, a.lookup(c[0], c[1]))
		})
	}
}

func TestLookup_IsianTidakValid(t *testing.T) {
	a := newAPI(t)
	e := expectError(t, a.lookup("", "bukan-email"), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "account_name") == "" || fieldMessage(e, "email") == "" {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
}

func TestLookup_RateLimitPerIP(t *testing.T) {
	a := newAPI(t)
	ip := fromIP("10.99.0.1:40000")
	for i := range 5 {
		expectNoMatch(t, a.lookup("akun"+string(rune('a'+i)), "x@email.com", ip))
	}
	e := expectError(t, a.lookup("akunz", "x@email.com", ip), http.StatusTooManyRequests, CodeRateLimited)
	if e.Error.Message != "Terlalu banyak percobaan. Coba lagi beberapa menit lagi." {
		t.Errorf("pesan = %q", e.Error.Message)
	}
	// IP lain tidak ikut terkena.
	expectNoMatch(t, a.lookup("akunz", "x@email.com"))
}

func TestLookup_RateLimitPerNamaAkun(t *testing.T) {
	a := newAPI(t)
	a.mustRegister(p("budi", "budi"))
	// Setiap percobaan dari IP berbeda (bawaan send), tapi nama akunnya sama, termasuk beda penulisan.
	for _, acc := range []string{"budi", "BUDI", "@budi", " budi ", "Budi"} {
		expectNoMatch(t, a.lookup(acc, "tebak@email.com"))
	}
	expectError(t, a.lookup("budi", "budi@email.com"), http.StatusTooManyRequests, CodeRateLimited)
	// Nama akun lain tetap bisa.
	expectNoMatch(t, a.lookup("andi", "andi@email.com"))
}
