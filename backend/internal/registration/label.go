package registration

import "github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"

// TypeLabel adalah nama tipe yang dilihat orang. Di database dan API tetap 'solo' dan 'vip', supaya data lama
// dan kontrak dengan frontend tidak berubah; hanya tampilannya yang menjadi "Regular".
func TypeLabel(t sqlc.RegistrationType) string {
	if t == sqlc.RegistrationTypeVip {
		return "VIP"
	}
	return "Regular"
}
