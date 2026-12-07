//go:build integration

package httpapi

import (
	"net/http"
	"strings"
	"testing"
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

// Rundown di halaman undangan cukup dari /api/event, endpoint publik jadwal batch sudah dihapus.
func TestRundown_EndpointDihapus(t *testing.T) {
	a := newAPI(t)
	if w := a.send(http.MethodGet, "/api/rundown", nil); w.Code != http.StatusNotFound {
		t.Errorf("/api/rundown = %d %s", w.Code, w.Body)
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
