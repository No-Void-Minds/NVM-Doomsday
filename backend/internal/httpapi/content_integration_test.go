//go:build integration

package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

type rundownItem struct {
	TimeLabel string `json:"time_label"`
	Title     string `json:"title"`
	Highlight bool   `json:"highlight"`
}

func (a *api) putRundown(items []rundownItem) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(http.MethodPut, "/api/admin/rundown", map[string]any{"items": items})
}

func (a *api) publicRundown() []rundownItem {
	a.t.Helper()
	w := a.send(http.MethodGet, "/api/event-rundown", nil)
	if w.Code != http.StatusOK {
		a.t.Fatalf("event-rundown = %d %s", w.Code, w.Body)
	}
	return decode[struct {
		Items []rundownItem `json:"items"`
	}](a.t, w).Items
}

var seedRundown = []rundownItem{
	{"15.00 - 18.00 WIB", "Ticket exchange and get the special package Doomsday Collection", false},
	{"16.00 WIB", "Enjoy the Fashion Showcase", false},
	{"18.00 WIB", "Witness Avengers: Doomsday", true},
}

// Endpoint publik hanya berisi baris rundown: tanpa id, jam simpan, data acara, atau batch apa pun.
func TestRundown_PublikHanyaIsiRundown(t *testing.T) {
	a := newAPI(t)
	a.newBatch("Gelombang Rahasia", &batchOpens, &batchCloses)
	w := a.send(http.MethodGet, "/api/event-rundown", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "public, max-age=60" {
		t.Fatalf("event-rundown = %d, Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
	}
	var raw map[string][]map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != 1 || raw["items"] == nil {
		t.Fatalf("kunci teratas = %s", w.Body)
	}
	for _, it := range raw["items"] {
		keys := make([]string, 0, len(it))
		for k := range it {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		if strings.Join(keys, ",") != "highlight,time_label,title" {
			t.Errorf("field baris = %v", keys)
		}
	}
	if body := w.Body.String(); strings.Contains(body, "Gelombang") || strings.Contains(body, "batch") {
		t.Errorf("membocorkan batch: %s", body)
	}
	if got := a.publicRundown(); !slices.Equal(got, seedRundown) {
		t.Errorf("seed = %+v", got)
	}
}

func TestRundown_AdminButuhLogin(t *testing.T) {
	a := newAPI(t)
	expectError(t, a.send(http.MethodGet, "/api/admin/rundown", nil), http.StatusUnauthorized, CodeUnauthorized)
	expectError(t, a.putRundown(nil), http.StatusUnauthorized, CodeUnauthorized)
	expectError(t, a.send(http.MethodPut, "/api/admin/event-note", map[string]any{"event_note": "x"}), http.StatusUnauthorized, CodeUnauthorized)
	if got := a.publicRundown(); !slices.Equal(got, seedRundown) {
		t.Errorf("rundown berubah tanpa login: %+v", got)
	}
}

// Simpan seluruh rundown: urutan kiriman jadi urutan tampil, spasi di tepi dirapikan, highlight boleh kosong.
func TestRundown_AdminSimpanSemua(t *testing.T) {
	a := newAPI(t)
	a.login()
	next := []rundownItem{
		{" 18.00 WIB ", " Witness Avengers: Doomsday ", true},
		{"15.00 - 18.00 WIB", "Ticket exchange", false},
	}
	if w := a.putRundown(next); w.Code != http.StatusOK {
		t.Fatalf("simpan = %d %s", w.Code, w.Body)
	}
	want := []rundownItem{{"18.00 WIB", "Witness Avengers: Doomsday", true}, {"15.00 - 18.00 WIB", "Ticket exchange", false}}
	if got := a.publicRundown(); !slices.Equal(got, want) {
		t.Errorf("publik = %+v", got)
	}
	// Admin melihat isi yang sama.
	w := a.send(http.MethodGet, "/api/admin/rundown", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("admin rundown = %d %q", w.Code, w.Header().Get("Cache-Control"))
	}
	// Kosong boleh: bagian Rundown hilang dari halaman undangan.
	if w := a.putRundown([]rundownItem{}); w.Code != http.StatusOK {
		t.Fatalf("kosongkan = %d %s", w.Code, w.Body)
	}
	if got := a.publicRundown(); len(got) != 0 {
		t.Errorf("rundown kosong = %+v", got)
	}
}

// Kiriman yang salah ditolak dengan pesan di field-nya, dan rundown lama tidak berubah sama sekali.
func TestRundown_ValidasiTidakMengubahData(t *testing.T) {
	a := newAPI(t)
	a.login()
	thirteen := make([]rundownItem, 13)
	for i := range thirteen {
		thirteen[i] = rundownItem{"1", "A", false}
	}
	cases := []struct {
		name  string
		items []rundownItem
		field string
	}{
		{"13 baris", thirteen, "items"},
		{"dua highlight", []rundownItem{{"1", "A", true}, {"2", "B", true}}, "items"},
		{"judul 121", []rundownItem{{"1", strings.Repeat("a", 121), false}}, "items[0].title"},
		{"waktu 41", []rundownItem{{strings.Repeat("a", 41), "A", false}}, "items[0].time_label"},
		{"judul kosong", []rundownItem{{"1", "A", false}, {"2", "  ", false}}, "items[1].title"},
	}
	for _, c := range cases {
		e := expectError(t, a.putRundown(c.items), http.StatusUnprocessableEntity, CodeValidation)
		if fieldMessage(e, c.field) == "" {
			t.Errorf("%s: tanpa pesan di %s: %+v", c.name, c.field, e.Error.Fields)
		}
	}
	if got := a.publicRundown(); !slices.Equal(got, seedRundown) {
		t.Errorf("rundown berubah setelah kiriman ditolak: %+v", got)
	}
	// Tepat 12 baris dan batas panjang masih diterima.
	twelve := thirteen[:12]
	twelve[0] = rundownItem{strings.Repeat("é", 40), strings.Repeat("é", 120), true}
	if w := a.putRundown(twelve); w.Code != http.StatusOK {
		t.Errorf("12 baris = %d %s", w.Code, w.Body)
	}
}

// Jaring terakhir di database, untuk jalur selain API: paling banyak 12 baris dan satu highlight.
func TestRundown_ConstraintDatabase(t *testing.T) {
	a := newAPI(t)
	if err := a.env.ExecErr(`INSERT INTO rundown_items (sort_order, time_label, title, highlight) VALUES (4, '1', 'A', true)`); err == nil {
		t.Error("highlight kedua diterima")
	}
	if err := a.env.ExecErr(`INSERT INTO rundown_items (sort_order, time_label, title) VALUES (13, '1', 'A')`); err == nil {
		t.Error("urutan 13 diterima")
	}
	if err := a.env.ExecErr(`INSERT INTO rundown_items (sort_order, time_label, title) VALUES (5, '1', $1)`, strings.Repeat("a", 121)); err == nil {
		t.Error("judul 121 karakter diterima")
	}
}

// Catatan acara: tampil di /api/event, bisa diganti dan dikosongkan admin.
func TestEventNote_SetDanKosongkan(t *testing.T) {
	a := newAPI(t)
	note := func() any {
		w := a.send(http.MethodGet, "/api/event", nil)
		return decode[map[string]any](t, w)["event_note"]
	}
	if got := note(); got != "Free food & beverage for the first 100 people" {
		t.Errorf("seed = %v", got)
	}
	a.login()
	if w := a.send(http.MethodPut, "/api/admin/event-note", map[string]any{"event_note": "  Goodie bag untuk 50 orang pertama  "}); w.Code != http.StatusOK {
		t.Fatalf("ubah = %d %s", w.Code, w.Body)
	}
	if got := note(); got != "Goodie bag untuk 50 orang pertama" {
		t.Errorf("setelah ubah = %v", got)
	}
	e := expectError(t, a.send(http.MethodPut, "/api/admin/event-note", map[string]any{"event_note": strings.Repeat("a", 161)}),
		http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "event_note") != "Catatan acara maksimal 160 karakter." {
		t.Errorf("161 = %+v", e.Error)
	}
	for _, empty := range []any{"", "   ", nil} {
		if w := a.send(http.MethodPut, "/api/admin/event-note", map[string]any{"event_note": empty}); w.Code != http.StatusOK {
			t.Fatalf("%v: kosongkan = %d %s", empty, w.Code, w.Body)
		}
		if got := note(); got != nil {
			t.Errorf("%v: setelah dikosongkan = %v", empty, got)
		}
	}
}
