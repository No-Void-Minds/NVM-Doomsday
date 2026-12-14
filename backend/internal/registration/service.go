package registration

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

var ErrClosed = errors.New("pendaftaran ditutup")

// ValidationError untuk aturan yang baru bisa dicek di dalam transaksi, misalnya batas tamu VIP saat ini.
type ValidationError struct{ Fields []FieldError }

func (e *ValidationError) Error() string { return "input pendaftaran tidak valid" }

// DuplicateError: email atau username TikTok sudah dipakai registrasi lain yang belum batal.
type DuplicateError struct{ Fields []FieldError }

func (e *DuplicateError) Error() string { return "data sudah terdaftar" }

type Result struct {
	Code   string
	Type   sqlc.RegistrationType
	Status sqlc.RegistrationStatus
	Names  []string
	// True kalau idempotency key sudah pernah dipakai dan hasil lama yang dikembalikan.
	Replayed bool
}

type Service struct {
	pool *pgxpool.Pool
	// Jam untuk cek buka dan tutup batch. Diganti di test supaya tidak bergantung waktu nyata.
	Now func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, Now: time.Now}
}

const maxCodeAttempts = 5

func (s *Service) Register(ctx context.Context, in Input) (Result, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("mulai transaksi: %w", err)
	}
	// Tidak berpengaruh setelah Commit berhasil; membatalkan transaksi di semua jalur keluar lain.
	defer tx.Rollback(ctx)

	q := sqlc.New(s.pool).WithTx(tx)

	// Semua pendaftaran antre di kunci ini, jadi cek di bawahnya tidak bisa balapan (NFR-06).
	ev, err := q.LockEvent(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("kunci event: %w", err)
	}

	// Dicek setelah kunci, supaya dua kiriman dengan key yang sama tidak sama-sama lolos.
	existing, err := q.GetRegistrationByIdempotencyKey(ctx, in.IdempotencyKey)
	switch {
	case err == nil:
		return s.load(ctx, q, existing, true)
	case !errors.Is(err, pgx.ErrNoRows):
		return Result{}, fmt.Errorf("cek idempotency key: %w", err)
	}

	if !ev.IsOpen {
		return Result{}, ErrClosed
	}

	// Pendaftaran terbuka untuk umum (migrasi 0020). Tipe diputuskan di sini, di bawah kunci event: VIP kalau
	// username cocok dengan nama VIP aktif, selain itu Regular. Klien tidak bisa memilih tipe sendiri.
	primary := in.Attendees[0]
	key := NormalizeAccount(primary.AccountName)
	inv, found, err := matchInvited(ctx, q, primary.AccountName)
	vip := found && inv.Tier == sqlc.InviteTierVip
	switch {
	case err != nil:
		return Result{}, err
	case vip && inv.Used:
		return Result{}, ErrUsernameTaken
	}
	taken, err := q.TiktokKeyTaken(ctx, &key)
	switch {
	case err != nil:
		return Result{}, fmt.Errorf("cek username terdaftar: %w", err)
	case taken:
		return Result{}, ErrUsernameTaken
	}
	// Batch tetap berlaku seperti sebelumnya: pendaftaran hanya diterima selama ada batch yang terbuka.
	all, err := schedules(ctx, q)
	if err != nil {
		return Result{}, err
	}
	batchID, _, err := checkSchedules(all, s.Now())
	if err != nil {
		return Result{}, err
	}
	regType := sqlc.RegistrationTypeSolo
	if vip {
		regType = sqlc.RegistrationTypeVip
	}
	// Nama di daftar (VIP atau Regular) ditautkan supaya admin melihat siapa yang sudah memakainya. Nama Regular
	// yang sudah terpakai (cocok longgar dengan username lain) tidak memblokir: registrasi jalan tanpa tautan.
	var invitedID *uuid.UUID
	if found && !inv.Used {
		invitedID = &inv.ID
	}

	guests := len(in.Attendees) - 1
	if regType == sqlc.RegistrationTypeSolo && guests > 0 {
		return Result{}, &ValidationError{Fields: []FieldError{{
			Field:   "attendees",
			Message: "Username TikTok ini tidak ada di daftar VIP, jadi pendaftaran hanya untuk kamu sendiri.",
		}}}
	}
	if guests > int(ev.MaxGuestsVip) {
		return Result{}, &ValidationError{Fields: []FieldError{{
			Field:   "attendees",
			Message: GuestLimitText(int(ev.MaxGuestsVip)),
		}}}
	}

	if fields, err := duplicateEmails(ctx, q, in.Attendees); err != nil {
		return Result{}, err
	} else if len(fields) > 0 {
		return Result{}, &DuplicateError{Fields: fields}
	}

	code, err := uniqueCode(ctx, q)
	if err != nil {
		return Result{}, err
	}

	reg, err := q.InsertRegistration(ctx, sqlc.InsertRegistrationParams{
		Code:             code,
		Type:             regType,
		IdempotencyKey:   in.IdempotencyKey,
		InvitedAccountID: invitedID,
		BatchID:          &batchID,
		Phone:            &primary.Phone,
		TiktokUsername:   &primary.AccountName,
		TiktokKey:        &key,
	})
	if isUniqueViolation(err, "registrations_invited_account_active_key") ||
		isUniqueViolation(err, "registrations_tiktok_key_active_key") {
		// Seharusnya sudah tertangkap di atas. Ini jaring terakhir dari index unik.
		return Result{}, ErrUsernameTaken
	}
	if err != nil {
		return Result{}, fmt.Errorf("simpan registrasi: %w", err)
	}

	for i, a := range in.Attendees {
		role := sqlc.AttendeeRoleGuest
		if i == 0 {
			role = sqlc.AttendeeRolePrimary
		}
		err := q.InsertAttendee(ctx, sqlc.InsertAttendeeParams{
			RegistrationID: reg.ID,
			Role:           role,
			Position:       int16(i),
			FullName:       a.FullName,
			Email:          nullIfEmpty(a.Email),
			AccountName:    nullIfEmpty(a.AccountName),
			Size:           sizeParam(a.Size),
		})
		if isUniqueViolation(err, "attendees_email_active_key") {
			// Seharusnya sudah tertangkap duplicateEmails di atas. Ini jaring terakhir dari index unik.
			return Result{}, &DuplicateError{Fields: []FieldError{{
				Field:   fmt.Sprintf("attendees[%d].email", i),
				Message: "Email ini sudah terdaftar.",
			}}}
		}
		if err != nil {
			return Result{}, fmt.Errorf("simpan peserta %d: %w", i, err)
		}
	}

	res, err := s.load(ctx, q, reg, false)
	if err != nil {
		return Result{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("commit pendaftaran: %w", err)
	}
	return res, nil
}

func (s *Service) load(ctx context.Context, q *sqlc.Queries, reg sqlc.Registration, replayed bool) (Result, error) {
	attendees, err := q.ListAttendees(ctx, reg.ID)
	if err != nil {
		return Result{}, fmt.Errorf("ambil peserta: %w", err)
	}
	res := Result{
		Code:     reg.Code,
		Type:     reg.Type,
		Status:   reg.Status,
		Names:    make([]string, 0, len(attendees)),
		Replayed: replayed,
	}
	for _, a := range attendees {
		res.Names = append(res.Names, a.FullName)
	}
	return res, nil
}

func duplicateEmails(ctx context.Context, q *sqlc.Queries, attendees []Attendee) ([]FieldError, error) {
	// Tamu tidak punya email, jadi hanya email yang terisi yang dicek.
	emails := make([]string, 0, len(attendees))
	for _, a := range attendees {
		if a.Email != "" {
			emails = append(emails, a.Email)
		}
	}
	taken, err := q.FindActiveEmails(ctx, emails)
	if err != nil {
		return nil, fmt.Errorf("cek email terdaftar: %w", err)
	}
	if len(taken) == 0 {
		return nil, nil
	}

	takenSet := make(map[string]struct{}, len(taken))
	for _, e := range taken {
		takenSet[e] = struct{}{}
	}
	var fields []FieldError
	for i, a := range attendees {
		if _, ok := takenSet[a.Email]; ok && a.Email != "" {
			// Tidak menyebut siapa pemiliknya, hanya bahwa email itu sudah dipakai.
			fields = append(fields, FieldError{
				Field:   fmt.Sprintf("attendees[%d].email", i),
				Message: "Email ini sudah terdaftar.",
			})
		}
	}
	return fields, nil
}

// Cek sebelum insert aman dari balapan karena dijalankan di bawah kunci event.
func uniqueCode(ctx context.Context, q *sqlc.Queries) (string, error) {
	for range maxCodeAttempts {
		code, err := NewCode()
		if err != nil {
			return "", err
		}
		_, err = q.GetRegistrationByCode(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return code, nil
		}
		if err != nil {
			return "", fmt.Errorf("cek kode kembar: %w", err)
		}
	}
	return "", fmt.Errorf("gagal membuat kode unik setelah %d percobaan", maxCodeAttempts)
}

// Size kosong disimpan NULL, bukan string kosong (tamu lama dan tamu yang diubah lewat CLI tanpa size).
func sizeParam(s string) sqlc.NullClothingSize {
	return sqlc.NullClothingSize{ClothingSize: sqlc.ClothingSize(s), Valid: s != ""}
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}

// GuestLimitText: kalimat batas tamu VIP, sama dengan formulir. "sampai" hanya kalau tamunya lebih dari satu.
func GuestLimitText(n int) string {
	if n == 1 {
		return "Kamu boleh membawa 1 tamu."
	}
	return fmt.Sprintf("Kamu boleh membawa sampai %d tamu.", n)
}

// Email dan nama akun tamu disimpan NULL (migrasi 0014), bukan string kosong yang melanggar CHECK.
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func valueOf(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
