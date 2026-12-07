package registration

import (
	"testing"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/timezone"
)

func TestBatchStatus(t *testing.T) {
	opens := time.Date(2026, 12, 10, 9, 0, 0, 0, timezone.WIB)
	closes := time.Date(2026, 12, 14, 23, 59, 0, 0, timezone.WIB)
	cases := []struct {
		name string
		now  time.Time
		want BatchState
	}{
		{"sebelum buka", opens.Add(-time.Second), BatchNotOpen},
		{"tepat di menit buka", opens, BatchOpen},
		{"terbuka", opens.Add(48 * time.Hour), BatchOpen},
		{"tepat di menit tutup", closes, BatchOpen},
		{"detik terakhir menit tutup", closes.Add(59*time.Second + 999*time.Millisecond), BatchOpen},
		{"setelah tutup", closes.Add(time.Minute), BatchClosed},
	}
	for _, c := range cases {
		if got := BatchStatus(&opens, &closes, c.now); got != c.want {
			t.Errorf("%s: %s, mau %s", c.name, got, c.want)
		}
	}
	for _, sched := range [][2]*time.Time{{nil, &closes}, {&opens, nil}, {nil, nil}} {
		if got := BatchStatus(sched[0], sched[1], opens.Add(time.Hour)); got != BatchNotOpen {
			t.Errorf("jadwal kosong %v = %s", sched, got)
		}
	}
}

func TestInviteTimeError_Pesan(t *testing.T) {
	opens := time.Date(2026, 12, 10, 9, 0, 0, 0, timezone.WIB)
	closes := time.Date(2026, 12, 14, 23, 59, 0, 0, timezone.WIB)
	cases := map[string]*InviteTimeError{
		"Undangan kamu dibuka Kamis, 10 Desember 2026 pukul 09.00 WIB.":                                           {State: BatchNotOpen, At: &opens},
		"Batas konfirmasi undangan ini sudah lewat (Senin, 14 Desember 2026 pukul 23.59 WIB). Hubungi admin NVM.": {State: BatchClosed, At: &closes},
		"Undangan kamu belum dibuka. Hubungi admin NVM untuk jadwalnya.":                                          {State: BatchNotOpen},
	}
	for want, e := range cases {
		if e.Message() != want {
			t.Errorf("pesan = %q, mau %q", e.Message(), want)
		}
	}
}
