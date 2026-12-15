//go:build integration

package httpapi

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type checkinBody struct {
	Results []struct {
		ID          string     `json:"id"`
		Code        string     `json:"code"`
		Type        string     `json:"type"`
		Status      string     `json:"status"`
		CheckedInAt *time.Time `json:"checked_in_at"`
		Attendees   []struct {
			FullName string `json:"full_name"`
			Size     string `json:"size"`
		} `json:"attendees"`
	} `json:"results"`
	Summary checkinSummary `json:"summary"`
}

func (a *api) searchCheckin(q string) checkinBody {
	a.t.Helper()
	w := a.send(http.MethodGet, "/api/admin/checkin?q="+url.QueryEscape(q), nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		a.t.Fatalf("cari %q = %d %s", q, w.Code, w.Body)
	}
	return decode[checkinBody](a.t, w)
}

func (a *api) checkin(id string, in bool) *http.Response {
	a.t.Helper()
	method := http.MethodPost
	if !in {
		method = http.MethodDelete
	}
	return a.send(method, "/api/admin/registrations/"+id+"/checkin", nil).Result()
}

func (a *api) regID(code string) string {
	a.t.Helper()
	return a.searchCheckin(code).Results[0].ID
}

func TestCheckin_AuthWajib(t *testing.T) {
	a := newAPI(t)
	id := uuid.NewString()
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/checkin?q=a"},
		{http.MethodPost, "/api/admin/registrations/" + id + "/checkin"},
		{http.MethodDelete, "/api/admin/registrations/" + id + "/checkin"},
	} {
		expectError(t, a.send(c.method, c.path, nil), http.StatusUnauthorized, CodeUnauthorized)
	}
}

func TestCheckin_CariKodeTanpaAwalanDanNamaTamu(t *testing.T) {
	a := newAPI(t)
	a.addVip("vip_rani")
	vip := a.mustRegister(person{FullName: "Rani Wulandari", Email: "rani@email.com", AccountName: "vip_rani", Size: "L"},
		person{FullName: "Tono Sugiarto", Size: "XL"})
	a.mustRegister(p("Budi", "budi"))
	a.login()

	short := strings.TrimPrefix(vip.Code, "NVM-DD-")
	for _, q := range []string{vip.Code, short, strings.ToLower(short), "  " + short[:4] + " ", "tono", "SUGIAR", "wulan"} {
		got := a.searchCheckin(q)
		if len(got.Results) != 1 || got.Results[0].Code != vip.Code {
			t.Errorf("cari %q = %+v", q, got.Results)
			continue
		}
		r := got.Results[0]
		if r.Type != "vip" || r.Status != "confirmed" || r.CheckedInAt != nil || len(r.Attendees) != 2 ||
			r.Attendees[0].FullName != "Rani Wulandari" || r.Attendees[0].Size != "L" ||
			r.Attendees[1].FullName != "Tono Sugiarto" || r.Attendees[1].Size != "XL" {
			t.Errorf("hasil %q = %+v", q, r)
		}
	}
	// Karakter pola LIKE dipakai sebagai teks biasa.
	for _, q := range []string{"%", "_", "zzz"} {
		if got := a.searchCheckin(q); len(got.Results) != 0 {
			t.Errorf("cari %q = %+v", q, got.Results)
		}
	}
	// q kosong: hanya ringkasan.
	if got := a.searchCheckin(""); len(got.Results) != 0 || got.Summary != (checkinSummary{CheckedIn: 0, Total: 3}) {
		t.Errorf("q kosong = %+v", got)
	}
}

func TestCheckin_IdempotenBatalDanRingkasan(t *testing.T) {
	a := newAPI(t)
	a.addVip("vip_rani")
	vip := a.mustRegister(p("rani", "vip_rani"), person{FullName: "tamu satu"}, person{FullName: "tamu dua"})
	solo := a.mustRegister(p("budi", "budi"))
	gone := a.mustRegister(p("citra", "citra"))
	a.cancel(gone.Code)
	a.login()
	id := a.regID(vip.Code)

	type checkinRes struct {
		CheckedInAt time.Time      `json:"checked_in_at"`
		Already     bool           `json:"already"`
		Summary     checkinSummary `json:"summary"`
	}
	w := a.send(http.MethodPost, "/api/admin/registrations/"+id+"/checkin", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("check-in = %d %s", w.Code, w.Body)
	}
	first := decode[checkinRes](t, w)
	// Tiga orang (pendaftar dan dua tamu) hadir dari empat peserta registrasi yang tidak batal.
	if first.Already || first.Summary != (checkinSummary{CheckedIn: 3, Total: 4}) {
		t.Errorf("check-in pertama = %+v", first)
	}
	// Ditekan lagi (admin kedua): waktu pertama tidak ditimpa.
	time.Sleep(20 * time.Millisecond)
	second := decode[checkinRes](t, a.send(http.MethodPost, "/api/admin/registrations/"+id+"/checkin", nil))
	if !second.Already || !second.CheckedInAt.Equal(first.CheckedInAt) || second.Summary != first.Summary {
		t.Errorf("check-in kedua = %+v, pertama %+v", second, first)
	}
	if got := a.searchCheckin(vip.Code).Results[0].CheckedInAt; got == nil || !got.Equal(first.CheckedInAt) {
		t.Errorf("hasil cari setelah check-in = %v", got)
	}

	// Rekap admin ikut menghitung tamu.
	if s := decode[map[string]any](t, a.send(http.MethodGet, "/api/admin/summary", nil)); s["checked_in_attendees"] != 3.0 {
		t.Errorf("rekap check-in = %v", s["checked_in_attendees"])
	}

	if r := a.checkin(id, false); r.StatusCode != http.StatusNoContent {
		t.Fatalf("batal check-in = %d", r.StatusCode)
	}
	if got := a.searchCheckin(vip.Code); got.Results[0].CheckedInAt != nil || got.Summary.CheckedIn != 0 {
		t.Errorf("setelah batal = %+v", got)
	}

	// Registrasi batal tampil di pencarian tapi ditolak saat check-in.
	cancelled := a.searchCheckin(gone.Code).Results[0]
	if cancelled.Status != "cancelled" {
		t.Errorf("status = %s", cancelled.Status)
	}
	e := expectError(t, a.send(http.MethodPost, "/api/admin/registrations/"+cancelled.ID+"/checkin", nil),
		http.StatusConflict, CodeRegistrationCancelled)
	if e.Error.Message != "Registrasi batal tidak bisa check-in." {
		t.Errorf("pesan = %q", e.Error.Message)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE checked_in_at IS NOT NULL`); n != 0 {
		t.Errorf("%d registrasi tercatat check-in", n)
	}

	// Registrasi tidak ada atau id rusak: 404.
	expectError(t, a.send(http.MethodPost, "/api/admin/registrations/"+uuid.NewString()+"/checkin", nil), http.StatusNotFound, CodeNotFound)
	expectError(t, a.send(http.MethodDelete, "/api/admin/registrations/bukan-uuid/checkin", nil), http.StatusNotFound, CodeNotFound)

	// Export: dua kolom terakhir, tamu ikut status pendaftar utamanya.
	if r := a.checkin(a.regID(solo.Code), true); r.StatusCode != http.StatusOK {
		t.Fatalf("check-in solo = %d", r.StatusCode)
	}
	raw := a.send(http.MethodGet, "/api/admin/export?format=csv", nil).Body.Bytes()
	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if h := records[0]; h[len(h)-2] != "Check-in" || h[len(h)-1] != "Waktu check-in" {
		t.Errorf("judul kolom = %v", h)
	}
	for _, r := range records[1:] {
		done, at := r[len(r)-2], r[len(r)-1]
		wantDone := "tidak"
		if r[0] == solo.Code {
			wantDone = "ya"
		}
		if done != wantDone || (done == "ya") != (at != "") {
			t.Errorf("baris %v: check-in %q %q", r[:6], done, at)
		}
	}
}
