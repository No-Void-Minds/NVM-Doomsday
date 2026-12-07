package registration

import (
	"testing"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/timezone"
)

func TestComputeInviteStatus_TanpaKode(t *testing.T) {
	at := func(d, h int) *time.Time {
		v := time.Date(2026, 12, d, h, 0, 0, 0, timezone.WIB)
		return &v
	}
	now := *at(15, 12)
	lewat := Schedule{OpensAt: at(1, 9), ClosesAt: at(5, 23)}
	lewatAkhir := Schedule{OpensAt: at(2, 9), ClosesAt: at(10, 23)}
	buka := Schedule{OpensAt: at(14, 9), ClosesAt: at(16, 23)}
	bukaLama := Schedule{OpensAt: at(13, 9), ClosesAt: at(20, 23)}
	nanti := Schedule{OpensAt: at(18, 9), ClosesAt: at(19, 23)}
	nantiDekat := Schedule{OpensAt: at(17, 9), ClosesAt: at(19, 23)}
	kosong := Schedule{}
	setengah := Schedule{OpensAt: at(16, 9), ClosesAt: nil}

	cases := []struct {
		name   string
		all    []Schedule
		state  InviteState
		opens  *time.Time
		closes *time.Time
	}{
		{"terbuka menang, tutup paling akhir", []Schedule{lewat, nanti, buka, bukaLama}, InviteOpen, bukaLama.OpensAt, bukaLama.ClosesAt},
		{"tidak ada yang terbuka: paling dekat akan buka", []Schedule{lewat, nanti, nantiDekat}, InviteNotOpen, nantiDekat.OpensAt, nantiDekat.ClosesAt},
		{"semua lewat: tutup paling akhir", []Schedule{lewat, lewatAkhir, kosong}, InviteExpired, lewatAkhir.OpensAt, lewatAkhir.ClosesAt},
		{"jadwal setengah tidak dihitung akan buka", []Schedule{lewat, setengah}, InviteExpired, lewat.OpensAt, lewat.ClosesAt},
		{"tanpa jadwal sama sekali", []Schedule{kosong}, InviteExpired, nil, nil},
		{"belum ada batch", nil, InviteExpired, nil, nil},
	}
	for _, c := range cases {
		got := ComputeInviteStatus(true, nil, c.all, now)
		if got.State != c.state || got.OpensAt != c.opens || got.ClosesAt != c.closes {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
	if got := ComputeInviteStatus(false, &buka, []Schedule{buka}, now); got.State != InviteClosed {
		t.Errorf("is_open false = %s", got.State)
	}
}

func TestComputeInviteStatus_DenganKode(t *testing.T) {
	opens := time.Date(2026, 12, 10, 9, 0, 0, 0, timezone.WIB)
	closes := time.Date(2026, 12, 14, 23, 59, 0, 0, timezone.WIB)
	b := &Schedule{OpensAt: &opens, ClosesAt: &closes}
	// Dengan kode dikenal, daftar batch lain tidak dibaca sama sekali (nil).
	cases := map[time.Time]InviteState{
		opens.Add(-time.Minute):      InviteNotOpen,
		opens:                        InviteOpen,
		closes.Add(59 * time.Second): InviteOpen,
		closes.Add(time.Minute):      InviteExpired,
	}
	for now, want := range cases {
		if got := ComputeInviteStatus(true, b, nil, now); got.State != want || got.ClosesAt != &closes {
			t.Errorf("%s: %+v, mau %s", now, got, want)
		}
	}
	if got := ComputeInviteStatus(true, &Schedule{}, nil, opens); got.State != InviteNotOpen || got.OpensAt != nil {
		t.Errorf("batch tanpa jadwal = %+v", got)
	}
}
