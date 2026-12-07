//go:build integration

package httpapi

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestEvent_ShowUntil(t *testing.T) {
	a := newAPI(t)
	ev := decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if v, ok := ev["show_until"]; !ok || v != nil {
		t.Errorf("show_until kosong = %v (ada %v)", v, ok)
	}
	// Akhir tanpa mulai, sama dengan mulai, dan sebelum mulai ditolak CHECK.
	for _, sql := range []string{
		`UPDATE event_config SET show_at = NULL, show_until = '2026-12-16 23:00+07'`,
		`UPDATE event_config SET show_at = '2026-12-16 18:00+07', show_until = '2026-12-16 18:00+07'`,
		`UPDATE event_config SET show_at = '2026-12-16 18:00+07', show_until = '2026-12-16 17:00+07'`,
	} {
		if err := a.env.ExecErr(sql); err == nil || !strings.Contains(err.Error(), "event_config_show_until_after_start") {
			t.Errorf("%s: %v", sql, err)
		}
	}
	a.env.Exec(t, `UPDATE event_config SET show_at = '2026-12-16 18:00+07', show_until = '2026-12-16 23:00+07'`)
	ev = decode[map[string]any](t, a.send(http.MethodGet, "/api/event", nil))
	if ev["show_until"] != "2026-12-16T16:00:00Z" {
		t.Errorf("show_until = %v", ev["show_until"])
	}
}

// Rundown publik: hanya batch berjadwal lengkap, urut jam buka, tanpa link_code dan jumlah registrasi.
func TestRundown_HanyaFieldPublik(t *testing.T) {
	a := newAPI(t)
	a.setNow(batchOpens.Add(time.Hour))
	later, laterClose := batchCloses.Add(24*time.Hour), batchCloses.Add(48*time.Hour)
	past, pastClose := batchOpens.Add(-72*time.Hour), batchOpens.Add(-48*time.Hour)
	// Dibuat tidak urut, supaya urutan dari jam buka yang teruji.
	a.newBatch("Gelombang 2", &later, &laterClose)
	a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	a.newBatch("Tanpa jadwal", nil, nil)
	a.newBatch("Gelombang 0", &past, &pastClose)

	w := a.send(http.MethodGet, "/api/rundown", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "public, max-age=60" {
		t.Fatalf("rundown = %d %q", w.Code, w.Header().Get("Cache-Control"))
	}
	body := w.Body.String()
	for _, secret := range []string{"link_code", "registrations", "attendees", `"id"`} {
		if strings.Contains(body, secret) {
			t.Errorf("rundown membocorkan %s: %s", secret, body)
		}
	}
	got := decode[struct {
		Batches []map[string]any `json:"batches"`
	}](t, w)
	want := [][2]string{{"Gelombang 0", "closed"}, {"Gelombang 1", "open"}, {"Gelombang 2", "not_open"}}
	if len(got.Batches) != len(want) {
		t.Fatalf("rundown = %s", body)
	}
	for i, b := range got.Batches {
		if b["name"] != want[i][0] || b["state"] != want[i][1] || len(b) != 4 {
			t.Errorf("baris %d = %v, mau %v", i, b, want[i])
		}
	}
	if got.Batches[1]["opens_at"] != "2026-12-10T02:00:00Z" || got.Batches[1]["closes_at"] != "2026-12-14T16:59:00Z" {
		t.Errorf("jadwal = %v", got.Batches[1])
	}
}

// Pesan batas tamu mengikuti max_guests_vip: tanpa "sampai" kalau hanya satu tamu.
func TestRegistrasi_PesanSatuTamu(t *testing.T) {
	a := newAPI(t)
	a.addVip("vipa")
	a.env.Exec(t, `UPDATE event_config SET max_guests_vip = 1`)
	e := expectError(t, a.register(newReg(p("a0", "vipa"), p("a1", "x"), p("a2", "x"))), http.StatusUnprocessableEntity, CodeValidation)
	if fieldMessage(e, "attendees") != "Kamu boleh membawa 1 tamu." {
		t.Errorf("fields = %+v", e.Error.Fields)
	}
}
