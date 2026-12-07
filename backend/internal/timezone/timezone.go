package timezone

import (
	"fmt"
	"time"
)

// Indonesia tidak memakai jam musim panas, jadi offset tetap selalu benar, dan tidak bergantung pada
// data zona waktu yang sering tidak ada di image Docker berukuran kecil.
var WIB = time.FixedZone("WIB", 7*60*60)

var (
	days   = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	months = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus",
		"September", "Oktober", "November", "Desember"}
)

// Long: "Jumat, 18 Desember 2026 pukul 19.00 WIB", sama dengan formatDeadlineWIB di frontend.
// Ditulis tangan karena Go tidak punya nama hari dan bulan berbahasa Indonesia.
func Long(t time.Time) string {
	w := t.In(WIB)
	return fmt.Sprintf("%s, %d %s %d pukul %02d.%02d WIB",
		days[w.Weekday()], w.Day(), months[w.Month()-1], w.Year(), w.Hour(), w.Minute())
}
