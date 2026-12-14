package registration

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

// MsgCheckNoMatch sengaja sama untuk email salah, username salah, registrasi batal, atau isian kosong, supaya
// cek kartu tidak membocorkan email atau username mana yang terdaftar.
const MsgCheckNoMatch = "Data tidak ditemukan. Pastikan email dan username TikTok sama dengan saat daftar."

var ErrCheckNoMatch = errors.New("kartu tidak ditemukan")

type CardAttendee struct {
	FullName string
	// Kosong untuk tamu dari sebelum migrasi 0019.
	Size string
}

type Card struct {
	Type      sqlc.RegistrationType
	Status    sqlc.RegistrationStatus
	Attendees []CardAttendee
	// Kosong selama admin belum membuka kodenya (code_released_at NULL).
	Code string
}

// CheckCard mencocokkan email pendaftar utama dan username TikTok (dinormalisasi seperti saat daftar).
func (s *Service) CheckCard(ctx context.Context, email, account string) (Card, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	key := NormalizeAccount(CleanAccount(account))
	if email == "" || key == "" || len(email) > 254 || len(key) > 50 {
		return Card{}, ErrCheckNoMatch
	}
	q := sqlc.New(s.pool)
	reg, err := q.FindRegistrationForCheck(ctx, sqlc.FindRegistrationForCheckParams{Email: email, TiktokKey: key})
	if errors.Is(err, pgx.ErrNoRows) {
		return Card{}, ErrCheckNoMatch
	}
	if err != nil {
		return Card{}, fmt.Errorf("cari kartu: %w", err)
	}
	attendees, err := q.ListAttendees(ctx, reg.ID)
	if err != nil {
		return Card{}, fmt.Errorf("ambil peserta: %w", err)
	}
	card := Card{Type: reg.Type, Status: reg.Status, Attendees: make([]CardAttendee, 0, len(attendees))}
	for _, a := range attendees {
		card.Attendees = append(card.Attendees, CardAttendee{FullName: a.FullName, Size: string(a.Size.ClothingSize)})
	}
	if reg.CodeReleasedAt != nil {
		card.Code = reg.Code
	}
	return card, nil
}

// SetCodeReleased membuka (true) atau menyembunyikan lagi (false) kode registrasi untuk cek kartu publik.
func (s *Service) SetCodeReleased(ctx context.Context, id uuid.UUID, released bool) error {
	q := sqlc.New(s.pool)
	var n int64
	var err error
	if released {
		n, err = q.SetCodeReleased(ctx, id)
	} else {
		n, err = q.ClearCodeReleased(ctx, id)
	}
	if err != nil {
		return fmt.Errorf("ubah status kode: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
