//go:build integration

package httpapi

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

type cardBody struct {
	Type      string         `json:"type"`
	Status    string         `json:"status"`
	Attendees []cardAttendee `json:"attendees"`
	Code      *string        `json:"code"`
}

func (a *api) checkCard(email, account string) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(http.MethodPost, "/api/registrations/check", map[string]string{"email": email, "account_name": account})
}

func (a *api) releaseCode(id string, released bool) *httptest.ResponseRecorder {
	a.t.Helper()
	method := http.MethodPost
	if !released {
		method = http.MethodDelete
	}
	return a.send(method, "/api/admin/registrations/"+id+"/release-code", nil)
}

func (a *api) registrationID(code string) string {
	a.t.Helper()
	return a.env.QueryString(a.t, `SELECT id::text FROM registrations WHERE code = $1`, code)
}

func TestCekKartu_KodeHanyaSetelahDibuka(t *testing.T) {
	a := newAPI(t)
	a.addVip("vip_budi")
	r := a.mustRegister(person{FullName: "Budi", Email: "budi@email.com", AccountName: "@VIP_Budi", Size: "L"}, p("tamu", "x"))
	id := a.registrationID(r.Code)

	// Release dan unrelease butuh login admin.
	expectError(t, a.releaseCode(id, true), http.StatusUnauthorized, CodeUnauthorized)
	expectError(t, a.releaseCode(id, false), http.StatusUnauthorized, CodeUnauthorized)

	// Email beda huruf besar dan username dalam bentuk tautan tetap cocok (normalisasi sama dengan registrasi).
	check := func() *httptest.ResponseRecorder {
		w := a.checkCard(" BUDI@email.com ", "https://www.tiktok.com/@vip_budi")
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("cek = %d %s", w.Code, w.Body)
		}
		return w
	}
	w := check()
	expectNoCode(t, w, r.Code)
	c := decode[cardBody](t, w)
	if c.Type != "vip" || c.Status != "confirmed" || len(c.Attendees) != 2 ||
		c.Attendees[0] != (cardAttendee{"Budi", "L"}) || c.Attendees[1] != (cardAttendee{"tamu", "M"}) {
		t.Errorf("kartu = %+v", c)
	}

	a.login()
	if w := a.releaseCode(id, true); w.Code != http.StatusNoContent {
		t.Fatalf("release = %d %s", w.Code, w.Body)
	}
	if got := decode[cardBody](t, check()); got.Code == nil || *got.Code != r.Code {
		t.Errorf("setelah release kode = %v, mau %s", got.Code, r.Code)
	}
	if w := a.releaseCode(id, false); w.Code != http.StatusNoContent {
		t.Fatalf("unrelease = %d %s", w.Code, w.Body)
	}
	expectNoCode(t, check(), r.Code)

	expectError(t, a.releaseCode(uuid.NewString(), true), http.StatusNotFound, CodeNotFound)
	expectError(t, a.releaseCode("bukan-uuid", true), http.StatusNotFound, CodeNotFound)
}

func TestCekKartu_TidakCocok404Generik(t *testing.T) {
	a := newAPI(t)
	a.mustRegister(p("budi", "budi_nvm"))
	gone := a.mustRegister(p("citra", "citra_nvm"))
	a.cancel(gone.Code)

	for _, c := range []struct{ name, email, account string }{
		{"email salah", "salah@email.com", "budi_nvm"},
		{"username salah", "budi@email.com", "orang_lain"},
		{"keduanya kosong", "", ""},
		{"registrasi batal", "citra@email.com", "citra_nvm"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := expectError(t, a.checkCard(c.email, c.account), http.StatusNotFound, CodeNotFound)
			if e.Error.Message != registration.MsgCheckNoMatch || len(e.Error.Fields) != 0 {
				t.Errorf("pesan = %+v", e.Error)
			}
		})
	}
}

func TestAdmin_EksporKolomKodeDibuka(t *testing.T) {
	a := newAPI(t)
	a.login()
	codes := exportScenario(a)
	if w := a.releaseCode(a.registrationID(codes[2]), true); w.Code != http.StatusNoContent {
		t.Fatalf("release = %d", w.Code)
	}
	raw := a.send(http.MethodGet, "/api/admin/export?format=csv", nil).Body.Bytes()
	records, err := csv.NewReader(bytes.NewReader(raw[3:])).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range records {
		got = append(got, r[len(r)-1])
	}
	want := []string{"Kode dibuka", "tidak", "tidak", "tidak", "ya"}
	if len(got) != len(want) {
		t.Fatalf("kolom terakhir = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("kolom terakhir = %v, mau %v", got, want)
			break
		}
	}
	// Daftar admin ikut membawa waktu dibuka, terbaru di atas.
	list := decode[struct {
		Registrations []adminRegistration `json:"registrations"`
	}](t, a.send(http.MethodGet, "/api/admin/registrations", nil)).Registrations
	if list[0].Code != codes[2] || list[0].CodeReleasedAt == nil || list[1].CodeReleasedAt != nil {
		t.Errorf("daftar = %+v", list)
	}
}
