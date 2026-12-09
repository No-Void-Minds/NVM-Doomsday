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
func validDetails() map[string]any {
	return map[string]any{
		"cinema_name":    "  CGV Grand Indonesia  ",
		"address":        "Jl. M.H. Thamrin No. 1, Jakarta Pusat",
		"map_url":        "https://maps.app.goo.gl/abc123",
		"date":           "2026-12-18",
		"show_at":        "19:00",
		"show_until":     "23:00",
		"exchange_at":    "15:00",
		"exchange_until": "18:00",
		"event_note":     "  Goodie bag untuk 50 orang pertama  ",
	}
}

func TestEventDetails_AdminButuhLogin(t *testing.T) {
	a := newAPI(t)
	expectError(t, a.send(http.MethodGet, "/api/admin/event-details", nil), http.StatusUnauthorized, CodeUnauthorized)
	expectError(t, a.send(http.MethodPut, "/api/admin/event-details", validDetails()), http.StatusUnauthorized, CodeUnauthorized)
	if n := a.env.QueryInt(t, `SELECT count(*) FROM event_config WHERE cinema_name IS NULL AND show_at IS NULL`); n != 1 {
		t.Error("event_config berubah tanpa login")
	}
}

// Simpan lalu /api/event (yang dibaca kartu undangan) langsung berisi nilai baru. Jam dibaca sebagai WIB.
func TestEventDetails_SimpanDanTampilDiEvent(t *testing.T) {
	a := newAPI(t)
	a.login()
	w := a.send(http.MethodPut, "/api/admin/event-details", validDetails())
	if w.Code != http.StatusOK {
		t.Fatalf("simpan = %d %s", w.Code, w.Body)
	}
	got := decode[map[string]any](t, w)
	if got["cinema_name"] != "CGV Grand Indonesia" || got["show_at"] != "19:00" || got["date"] != "2026-12-18" ||
		got["event_note"] != "Goodie bag untuk 50 orang pertama" {
		t.Errorf("respons = %v", got)
	}
	ev := decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	want := map[string]any{
		"cinema_name":    "CGV Grand Indonesia",
		"map_url":        "https://maps.app.goo.gl/abc123",
		"show_at":        "2026-12-18T12:00:00Z",
		"show_until":     "2026-12-18T16:00:00Z",
		"exchange_at":    "2026-12-18T08:00:00Z",
		"exchange_until": "2026-12-18T11:00:00Z",
		"event_note":     "Goodie bag untuk 50 orang pertama",
	}
	for k, v := range want {
		if ev[k] != v {
			t.Errorf("/api/event %s = %v, mau %v", k, ev[k], v)
		}
	}
	if got := decode[map[string]any](t, a.send(http.MethodGet, "/api/admin/event-details", nil)); got["exchange_until"] != "18:00" {
		t.Errorf("GET admin = %v", got)
	}

	// Semua kosong: kartu kembali SOON, catatan hilang.
	empty := map[string]any{}
	for k := range validDetails() {
		empty[k] = ""
	}
	if w := a.send(http.MethodPut, "/api/admin/event-details", empty); w.Code != http.StatusOK {
		t.Fatalf("kosongkan = %d %s", w.Code, w.Body)
	}
	ev = decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	for _, k := range []string{"cinema_name", "address", "map_url", "show_at", "show_until", "exchange_at", "exchange_until", "event_note"} {
		if ev[k] != nil {
			t.Errorf("setelah dikosongkan %s = %v", k, ev[k])
		}
	}
}

func TestEventDetails_Validasi(t *testing.T) {
	a := newAPI(t)
	a.login()
	cases := []struct {
		name, field, value, wantField, msg string
	}{
		{"selesai sebelum mulai", "show_until", "18:30", "show_until", "Waktu selesai harus setelah waktu mulai."},
		{"exchange setelah acara", "exchange_at", "19:30", "exchange_at", "Ticket Exchange harus mulai sebelum atau tepat saat acara mulai."},
		{"exchange selesai sebelum mulai", "exchange_until", "14:00", "exchange_until", "Ticket Exchange selesai harus setelah mulainya."},
		{"format jam", "show_at", "7 malam", "show_at", "Format jam harus HH:MM."},
		{"format tanggal", "date", "18-12-2026", "date", "Format tanggal harus YYYY-MM-DD."},
		{"http", "map_url", "http://maps.app.goo.gl/abc", "map_url", "Link Google Maps harus diawali https://."},
		{"host lain", "map_url", "https://evil.example/maps", "map_url", "Link harus dari Google Maps, misalnya https://maps.app.goo.gl/... atau https://www.google.com/maps/..."},
		{"google bukan maps", "map_url", "https://www.google.com/search?q=cgv", "map_url", "Link harus dari Google Maps, misalnya https://maps.app.goo.gl/... atau https://www.google.com/maps/..."},
		{"lokasi panjang", "cinema_name", strings.Repeat("a", 101), "cinema_name", "Lokasi maksimal 100 karakter."},
		{"alamat panjang", "address", strings.Repeat("a", 301), "address", "Alamat maksimal 300 karakter."},
		{"catatan panjang", "event_note", strings.Repeat("a", 161), "event_note", "Catatan acara maksimal 160 karakter."},
	}
	for _, c := range cases {
		body := validDetails()
		body[c.field] = c.value
		e := expectError(t, a.send(http.MethodPut, "/api/admin/event-details", body), http.StatusUnprocessableEntity, CodeValidation)
		if got := fieldMessage(e, c.wantField); got != c.msg {
			t.Errorf("%s: %s = %q, mau %q", c.name, c.wantField, got, c.msg)
		}
	}
	// Jam tanpa tanggal.
	body := validDetails()
	body["date"] = ""
	e := expectError(t, a.send(http.MethodPut, "/api/admin/event-details", body), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "date") != "Isi tanggal dulu." {
		t.Errorf("tanpa tanggal = %+v", e.Error)
	}
	// Jam kumpul (dari CLI) setelah waktu mulai baru ditolak.
	a.env.Exec(t, `UPDATE event_config SET gather_at = '2026-12-18 20:00+07'`)
	e = expectError(t, a.send(http.MethodPut, "/api/admin/event-details", validDetails()), http.StatusUnprocessableEntity, CodeValidation)
	if !strings.Contains(fieldMessage(e, "show_at"), "jam kumpul") {
		t.Errorf("jam kumpul = %+v", e.Error)
	}
	if n := a.env.QueryInt(t, `SELECT count(*) FROM event_config WHERE cinema_name IS NULL AND show_at IS NULL`); n != 1 {
		t.Error("kiriman yang ditolak tetap mengubah event_config")
	}
}
