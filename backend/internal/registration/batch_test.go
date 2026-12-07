package registration

import (
	"testing"
	"time"

	"github.com/google/uuid"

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
		"Konfirmasi dibuka lagi Kamis, 10 Desember 2026 pukul 09.00 WIB.":                            {State: BatchNotOpen, At: &opens},
		"Batas konfirmasi sudah lewat (Senin, 14 Desember 2026 pukul 23.59 WIB). Hubungi admin NVM.": {State: BatchClosed, At: &closes},
		"Konfirmasi belum dibuka. Hubungi admin NVM untuk jadwalnya.":                                {State: BatchNotOpen},
	}
	for want, e := range cases {
		if e.Message() != want {
			t.Errorf("pesan = %q, mau %q", e.Message(), want)
		}
	}
}

func TestCheckSchedules(t *testing.T) {
	at := func(d, h int) *time.Time {
		v := time.Date(2026, 12, d, h, 0, 0, 0, timezone.WIB)
		return &v
	}
	a := Schedule{ID: uuid.New(), OpensAt: at(1, 9), ClosesAt: at(5, 23)}
	b := Schedule{ID: uuid.New(), OpensAt: at(3, 9), ClosesAt: at(8, 23)}
	c := Schedule{ID: uuid.New(), OpensAt: at(10, 9), ClosesAt: at(12, 23)}
	all := []Schedule{a, b, c}

	// Dua batch terbuka: registrasi dicatat di yang tutup paling awal, batas tampil yang paling akhir.
	id, closes, err := checkSchedules(all, *at(4, 12))
	if err != nil || id != a.ID || !closes.Equal(*b.ClosesAt) {
		t.Errorf("dua terbuka: %s %s %v", id, closes, err)
	}

	// Jeda antar batch: belum buka, jamnya jam buka batch berikutnya.
	_, _, err = checkSchedules(all, *at(9, 12))
	if e, ok := err.(*InviteTimeError); !ok || e.State != BatchNotOpen || !e.At.Equal(*c.OpensAt) {
		t.Errorf("jeda: %v", err)
	}

	// Setelah batch terakhir: sudah lewat, jamnya jam tutup paling akhir.
	_, _, err = checkSchedules(all, *at(13, 12))
	if e, ok := err.(*InviteTimeError); !ok || e.State != BatchClosed || !e.At.Equal(*c.ClosesAt) {
		t.Errorf("setelah terakhir: %v", err)
	}

	_, _, err = checkSchedules([]Schedule{{ID: uuid.New()}}, *at(4, 12))
	if e, ok := err.(*InviteTimeError); !ok || e.State != BatchNotOpen || e.At != nil {
		t.Errorf("tanpa jadwal: %v", err)
	}
}
