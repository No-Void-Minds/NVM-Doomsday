package registration

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

// ErrNoMatch: nama akun dan email tidak cocok dengan pendaftar utama mana pun yang belum batal.
// Satu error untuk semua sebab, supaya pemanggil tidak bisa membedakan email salah dari nama salah.
var ErrNoMatch = errors.New("pendaftaran tidak ditemukan")

const MsgNoMatch = "Nama akun dan email tidak cocok dengan pendaftaran mana pun."

// ValidateLookup menormalkan isian seperti saat mendaftar: nama akun dipangkas, email dipangkas dan huruf kecil.
func ValidateLookup(rawAccount, rawEmail string) (string, string, []FieldError) {
	account, errs := ValidateAccount(rawAccount)
	email := strings.ToLower(strings.TrimSpace(rawEmail))
	if msg := emailProblem(email); msg != "" {
		errs = append(errs, FieldError{Field: "email", Message: msg})
	}
	return account, email, errs
}

// Lookup mencari kartu pendaftar utama untuk ditampilkan lagi di perangkat lain.
func (s *Service) Lookup(ctx context.Context, account, email string) (Result, error) {
	row, err := sqlc.New(s.pool).LookupRegistration(ctx, email)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Result{}, ErrNoMatch
	case err != nil:
		return Result{}, fmt.Errorf("cari pendaftaran: %w", err)
	// Email sudah menunjuk satu pendaftaran, jadi nama akun cukup cocok di kunci longgar, sama seperti saat
	// mendaftar ("iben md" untuk pendaftaran atas nama "Iben M.D.").
	case LooseKey(NormalizeAccount(row.AccountName)) != LooseKey(NormalizeAccount(account)):
		return Result{}, ErrNoMatch
	}
	return Result{Code: row.Code, Type: row.Type, Status: row.Status, Names: row.Names}, nil
}
