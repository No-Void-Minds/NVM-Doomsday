package registration

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

var ErrNotFound = errors.New("kode registrasi tidak ditemukan")

type Snapshot struct {
	Status    sqlc.RegistrationStatus
	Attendees int
	// Peserta terkonfirmasi di seluruh acara, supaya admin melihat dampak pembatalan.
	Confirmed int64
}

type Change struct {
	Code   string
	Before Snapshot
	After  Snapshot
}

// Cancel memakai kunci event yang sama dengan pendaftaran, supaya nama undangan yang dibebaskan tidak
// balapan dengan pendaftar baru yang memakai nama yang sama.
func (s *Service) Cancel(ctx context.Context, rawCode string) (Change, error) {
	code, ok := NormalizeCode(rawCode)
	if !ok {
		return Change{}, errors.New("format kode tidak valid, contoh: NVM-DD-ABC234")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Change{}, fmt.Errorf("mulai transaksi: %w", err)
	}
	defer tx.Rollback(ctx)
	q := sqlc.New(s.pool).WithTx(tx)

	if _, err := q.LockEvent(ctx); err != nil {
		return Change{}, fmt.Errorf("kunci event: %w", err)
	}
	reg, err := q.GetRegistrationByCode(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return Change{}, ErrNotFound
	}
	if err != nil {
		return Change{}, fmt.Errorf("ambil registrasi: %w", err)
	}
	if reg.Status == sqlc.RegistrationStatusCancelled {
		return Change{}, errors.New("registrasi ini sudah batal")
	}

	before, err := snapshot(ctx, q, reg)
	if err != nil {
		return Change{}, err
	}
	// status_changed_at dan attendees.is_active diperbarui trigger migrasi 0002.
	updated, err := q.UpdateRegistrationStatus(ctx, sqlc.UpdateRegistrationStatusParams{
		Status: sqlc.RegistrationStatusCancelled, Code: code,
	})
	if err != nil {
		return Change{}, fmt.Errorf("ubah status: %w", err)
	}
	after, err := snapshot(ctx, q, updated)
	if err != nil {
		return Change{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Change{}, fmt.Errorf("commit: %w", err)
	}
	return Change{Code: code, Before: before, After: after}, nil
}

func snapshot(ctx context.Context, q *sqlc.Queries, reg sqlc.Registration) (Snapshot, error) {
	attendees, err := q.ListAttendees(ctx, reg.ID)
	if err != nil {
		return Snapshot{}, fmt.Errorf("ambil peserta: %w", err)
	}
	sum, err := q.CountSummary(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("hitung peserta: %w", err)
	}
	return Snapshot{Status: reg.Status, Attendees: len(attendees), Confirmed: sum.ConfirmedAttendees}, nil
}

// Nil berarti field itu tidak diubah.
type AttendeePatch struct {
	FullName    *string
	Email       *string
	AccountName *string
	// Hanya untuk posisi 0. Untuk tamu ditolak validasi.
	Size *string
}

type AttendeeChange struct {
	Code     string
	Position int
	Before   Attendee
	After    Attendee
}

func (s *Service) UpdateAttendee(ctx context.Context, rawCode string, position int, patch AttendeePatch) (AttendeeChange, error) {
	code, ok := NormalizeCode(rawCode)
	if !ok {
		return AttendeeChange{}, errors.New("format kode tidak valid, contoh: NVM-DD-ABC234")
	}
	if position < 0 || position > maxGuestsHard {
		return AttendeeChange{}, fmt.Errorf("posisi harus 0 (pendaftar) sampai %d (tamu)", maxGuestsHard)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AttendeeChange{}, fmt.Errorf("mulai transaksi: %w", err)
	}
	defer tx.Rollback(ctx)
	q := sqlc.New(s.pool).WithTx(tx)
	reg, err := q.GetRegistrationByCode(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return AttendeeChange{}, ErrNotFound
	}
	if err != nil {
		return AttendeeChange{}, fmt.Errorf("ambil registrasi: %w", err)
	}
	attendees, err := q.ListAttendees(ctx, reg.ID)
	if err != nil {
		return AttendeeChange{}, fmt.Errorf("ambil peserta: %w", err)
	}

	var current *sqlc.Attendee
	for i := range attendees {
		if int(attendees[i].Position) == position {
			current = &attendees[i]
		}
	}
	if current == nil {
		return AttendeeChange{}, fmt.Errorf("registrasi ini tidak punya peserta di posisi %d", position)
	}

	before := Attendee{
		FullName:    current.FullName,
		Email:       valueOf(current.Email),
		AccountName: valueOf(current.AccountName),
		Size:        string(current.Size.ClothingSize),
	}
	req := AttendeeRequest(before)
	if patch.FullName != nil {
		req.FullName = *patch.FullName
	}
	if patch.Email != nil {
		req.Email = *patch.Email
	}
	if patch.AccountName != nil {
		req.AccountName = *patch.AccountName
	}
	if patch.Size != nil {
		req.Size = *patch.Size
	}

	after, errs := ValidateAttendee(req, position == 0)
	if len(errs) > 0 {
		msgs := make([]string, len(errs))
		for i, e := range errs {
			msgs[i] = e.Message
		}
		return AttendeeChange{}, errors.New(strings.Join(msgs, " "))
	}
	if after == before {
		return AttendeeChange{}, errors.New("tidak ada yang berubah")
	}

	_, err = q.UpdateAttendee(ctx, sqlc.UpdateAttendeeParams{
		FullName:    after.FullName,
		Email:       nullIfEmpty(after.Email),
		AccountName: nullIfEmpty(after.AccountName),
		Size:        sizeParam(after.Size),
		Code:        code,
		Position:    int16(position),
	})
	if isUniqueViolation(err, "attendees_email_active_key") {
		return AttendeeChange{}, errors.New("email ini sudah dipakai peserta aktif lain")
	}
	if err != nil {
		return AttendeeChange{}, fmt.Errorf("simpan perubahan: %w", err)
	}
	if position == 0 && after.AccountName != before.AccountName {
		key := NormalizeAccount(after.AccountName)
		err = q.UpdateRegistrationTiktok(ctx, sqlc.UpdateRegistrationTiktokParams{
			TiktokUsername: &after.AccountName, TiktokKey: &key, Code: code,
		})
		if isUniqueViolation(err, "registrations_tiktok_key_active_key") {
			return AttendeeChange{}, errors.New("username TikTok ini sudah dipakai registrasi aktif lain")
		}
		if err != nil {
			return AttendeeChange{}, fmt.Errorf("simpan username TikTok: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return AttendeeChange{}, fmt.Errorf("simpan perubahan: %w", err)
	}
	return AttendeeChange{Code: code, Position: position, Before: before, After: after}, nil
}
