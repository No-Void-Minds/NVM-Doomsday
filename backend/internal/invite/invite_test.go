package invite

import (
	"testing"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

func TestParseTier(t *testing.T) {
	ok := map[string]sqlc.InviteTier{"regular": sqlc.InviteTierRegular, " VIP ": sqlc.InviteTierVip, "Regular": sqlc.InviteTierRegular}
	for in, want := range ok {
		if got, valid := ParseTier(in); !valid || got != want {
			t.Errorf("%q = %q %v, mau %q", in, got, valid, want)
		}
	}
	// Kosong sengaja ditolak, supaya nama tidak masuk daftar yang salah karena admin lupa menyebutnya.
	for _, in := range []string{"", "solo", "reguler", "vvip"} {
		if _, valid := ParseTier(in); valid {
			t.Errorf("%q diterima", in)
		}
	}
	if Label(sqlc.InviteTierVip) != "VIP" || Label(sqlc.InviteTierRegular) != "Regular" {
		t.Error("label tier salah")
	}
}
