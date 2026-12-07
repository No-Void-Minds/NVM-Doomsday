package invite

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

var ErrBatchNotFound = errors.New("batch tidak ditemukan")

// BatchError: isian batch dari admin ditolak, pesannya siap ditampilkan.
type BatchError struct{ Message string }

func (e *BatchError) Error() string { return e.Message }

type Batch struct {
	ID   uuid.UUID
	Name string
	// Kode di link undangan batch ini: /?b={LinkCode}.
	LinkCode string
	OpensAt  *time.Time
	ClosesAt *time.Time
	// Dihitung dari jam service, aturan yang sama dengan pendaftaran.
	State               registration.BatchState
	ActiveNames         int64
	ActiveRegistrations int64
	ConfirmedAttendees  int64
	CreatedAt           time.Time
}

// BatchInput: jadwal nil berarti dikosongkan (batch dianggap belum buka).
type BatchInput struct {
	Name     string
	OpensAt  *time.Time
	ClosesAt *time.Time
}

func (s *Service) ListBatches(ctx context.Context) ([]Batch, error) {
	rows, err := s.q.ListInviteBatches(ctx)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar batch: %w", err)
	}
	now := s.Now()
	out := make([]Batch, len(rows))
	for i, r := range rows {
		out[i] = Batch{
			ID: r.ID, Name: r.Name, LinkCode: r.LinkCode, OpensAt: r.OpensAt, ClosesAt: r.ClosesAt,
			State:       registration.BatchStatus(r.OpensAt, r.ClosesAt, now),
			ActiveNames: r.ActiveNames, ActiveRegistrations: r.ActiveRegistrations,
			ConfirmedAttendees: r.ConfirmedAttendees, CreatedAt: r.CreatedAt,
		}
	}
	return out, nil
}

func (s *Service) CreateBatch(ctx context.Context, in BatchInput) (sqlc.InviteBatch, error) {
	in, err := cleanBatch(in)
	if err != nil {
		return sqlc.InviteBatch{}, err
	}
	b, err := s.q.InsertInviteBatch(ctx, sqlc.InsertInviteBatchParams{Name: in.Name, OpensAt: in.OpensAt, ClosesAt: in.ClosesAt})
	return b, batchWriteError(err)
}

// UpdateBatch mengganti nama dan kedua jadwal sekaligus, supaya admin tidak perlu memikirkan urutan
// mengubah jam buka dan tutup.
func (s *Service) UpdateBatch(ctx context.Context, id uuid.UUID, in BatchInput) (sqlc.InviteBatch, error) {
	in, err := cleanBatch(in)
	if err != nil {
		return sqlc.InviteBatch{}, err
	}
	b, err := s.q.UpdateInviteBatch(ctx, sqlc.UpdateInviteBatchParams{ID: id, Name: in.Name, OpensAt: in.OpensAt, ClosesAt: in.ClosesAt})
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.InviteBatch{}, ErrBatchNotFound
	}
	return b, batchWriteError(err)
}

func (s *Service) BatchByName(ctx context.Context, name string) (sqlc.InviteBatch, error) {
	b, err := s.q.GetInviteBatchByName(ctx, strings.TrimSpace(name))
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.InviteBatch{}, fmt.Errorf("batch %q tidak ditemukan, lihat daftarnya dengan: doomsday-admin batch list", strings.TrimSpace(name))
	}
	return b, err
}

// MoveBatch ditolak kalau nama sedang dipakai registrasi aktif, sama seperti pindah tier.
func (s *Service) MoveBatch(ctx context.Context, id, batchID uuid.UUID) (Account, error) {
	if _, err := s.q.GetInvitedAccount(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	} else if err != nil {
		return Account{}, fmt.Errorf("cari nama undangan: %w", err)
	}
	if _, err := s.q.GetInviteBatch(ctx, batchID); errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrBatchNotFound
	} else if err != nil {
		return Account{}, fmt.Errorf("cari batch: %w", err)
	}
	row, err := s.q.MoveInvitedAccountBatch(ctx, sqlc.MoveInvitedAccountBatchParams{ID: id, BatchID: batchID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrBatchInUse
	}
	if err != nil {
		return Account{}, fmt.Errorf("pindah batch: %w", err)
	}
	return toAccount(row), nil
}

// Jadwal disimpan per menit: detik diabaikan, karena admin hanya mengisi "HH:MM".
func cleanBatch(in BatchInput) (BatchInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return in, &BatchError{"Nama batch wajib diisi."}
	case utf8.RuneCountInString(in.Name) > 50:
		return in, &BatchError{"Nama batch maksimal 50 karakter."}
	}
	for _, t := range []**time.Time{&in.OpensAt, &in.ClosesAt} {
		if *t != nil {
			m := (*t).Truncate(time.Minute)
			*t = &m
		}
	}
	if in.OpensAt != nil && in.ClosesAt != nil && !in.OpensAt.Before(*in.ClosesAt) {
		return in, &BatchError{"Jam buka harus sebelum jam tutup."}
	}
	return in, nil
}

func batchWriteError(err error) error {
	var pgErr *pgconn.PgError
	// Kode link yang bentrok (peluangnya sangat kecil) bukan salah admin: jatuh ke error server, simpan lagi.
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "invite_batches_name_key" {
		return &BatchError{"Nama batch sudah dipakai."}
	}
	if err != nil {
		return fmt.Errorf("simpan batch: %w", err)
	}
	return nil
}
