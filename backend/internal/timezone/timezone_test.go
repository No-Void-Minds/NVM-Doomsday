package timezone

import (
	"testing"
	"time"
)

func TestLong(t *testing.T) {
	cases := map[time.Time]string{
		// 12.00 UTC sama dengan 19.00 WIB.
		time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC): "Jumat, 18 Desember 2026 pukul 19.00 WIB",
		// Lewat tengah malam WIB: hari dan tanggal ikut berganti.
		time.Date(2026, 12, 31, 17, 5, 0, 0, time.UTC): "Jumat, 1 Januari 2027 pukul 00.05 WIB",
		time.Date(2026, 3, 1, 16, 59, 0, 0, WIB):       "Minggu, 1 Maret 2026 pukul 16.59 WIB",
	}
	for in, want := range cases {
		if got := Long(in); got != want {
			t.Errorf("Long(%v) = %q, mau %q", in, got, want)
		}
	}
}
