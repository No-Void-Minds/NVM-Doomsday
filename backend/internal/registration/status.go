package registration

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

// Keadaan undangan untuk amplop. expired dipakai untuk batch yang sudah lewat (BatchClosed), karena closed
// di sini berarti pendaftaran ditutup admin lewat is_open.
type InviteState string

const (
	InviteOpen    InviteState = "open"
	InviteNotOpen InviteState = "not_open"
	InviteExpired InviteState = "expired"
	InviteClosed  InviteState = "closed"
)

type InviteStatus struct {
	State    InviteState
	OpensAt  *time.Time
	ClosesAt *time.Time
}

type Schedule struct {
	OpensAt  *time.Time
	ClosesAt *time.Time
}

// ComputeInviteStatus. batch nil berarti tanpa kode atau kode tidak dikenal: keadaan umum dari semua batch.
// Tanpa kode, batch terbuka yang tutup paling akhir dipilih, lalu batch yang paling dekat akan buka, lalu
// batch yang paling akhir tutup. Batch tanpa jadwal tidak pernah terbuka atau akan buka.
func ComputeInviteStatus(isOpen bool, batch *Schedule, all []Schedule, now time.Time) InviteStatus {
	if !isOpen {
		return InviteStatus{State: InviteClosed}
	}
	if batch != nil {
		switch BatchStatus(batch.OpensAt, batch.ClosesAt, now) {
		case BatchOpen:
			return InviteStatus{State: InviteOpen, OpensAt: batch.OpensAt, ClosesAt: batch.ClosesAt}
		case BatchNotOpen:
			return InviteStatus{State: InviteNotOpen, OpensAt: batch.OpensAt, ClosesAt: batch.ClosesAt}
		}
		return InviteStatus{State: InviteExpired, OpensAt: batch.OpensAt, ClosesAt: batch.ClosesAt}
	}

	var open, next, last *Schedule
	for i := range all {
		b := &all[i]
		switch {
		case BatchStatus(b.OpensAt, b.ClosesAt, now) == BatchOpen:
			if open == nil || b.ClosesAt.After(*open.ClosesAt) {
				open = b
			}
		case b.OpensAt != nil && b.ClosesAt != nil && now.Before(*b.OpensAt):
			if next == nil || b.OpensAt.Before(*next.OpensAt) {
				next = b
			}
		case b.ClosesAt != nil:
			if last == nil || b.ClosesAt.After(*last.ClosesAt) {
				last = b
			}
		}
	}
	switch {
	case open != nil:
		return InviteStatus{State: InviteOpen, OpensAt: open.OpensAt, ClosesAt: open.ClosesAt}
	case next != nil:
		return InviteStatus{State: InviteNotOpen, OpensAt: next.OpensAt, ClosesAt: next.ClosesAt}
	case last != nil:
		return InviteStatus{State: InviteExpired, OpensAt: last.OpensAt, ClosesAt: last.ClosesAt}
	}
	// Belum ada batch berjadwal sama sekali: amplop tetap tersegel, tanpa tanggal.
	return InviteStatus{State: InviteExpired}
}

// InviteStatus membaca event, batch dari kode link (kalau ada), dan semua jadwal batch.
func (s *Service) InviteStatus(ctx context.Context, linkCode string) (InviteStatus, error) {
	q := sqlc.New(s.pool)
	event, err := q.GetEvent(ctx)
	if err != nil {
		return InviteStatus{}, fmt.Errorf("ambil event: %w", err)
	}
	now := s.Now()
	if linkCode != "" {
		b, err := q.GetInviteBatchByLinkCode(ctx, linkCode)
		switch {
		case err == nil:
			return ComputeInviteStatus(event.IsOpen, &Schedule{b.OpensAt, b.ClosesAt}, nil, now), nil
		case !errors.Is(err, pgx.ErrNoRows):
			return InviteStatus{}, fmt.Errorf("cari batch dari kode link: %w", err)
		}
	}
	rows, err := q.ListBatchSchedules(ctx)
	if err != nil {
		return InviteStatus{}, fmt.Errorf("ambil jadwal batch: %w", err)
	}
	all := make([]Schedule, len(rows))
	for i, r := range rows {
		all[i] = Schedule{r.OpensAt, r.ClosesAt}
	}
	return ComputeInviteStatus(event.IsOpen, nil, all, now), nil
}
