package registration

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
	"unicode"
)

// ErrAccountTaken: nama akun undangan sudah dipakai registrasi lain yang belum batal.
var ErrAccountTaken = errors.New("nama akun sudah dipakai")

// ErrNotInvited: nama akun tidak ada di daftar Regular maupun VIP, atau sudah dinonaktifkan.
var ErrNotInvited = errors.New("nama akun tidak ada di daftar undangan")

const MsgNotInvited = "Nama akun ini belum ada di daftar undangan. Hubungi admin NVM."

// Dipakai API dan frontend. Pemilik akun bisa melihat kartunya lagi lewat /api/registrations/lookup.
const MsgAccountTaken = "Nama akun ini sudah terdaftar. Kalau ini nama akunmu, lihat kartumu dengan email yang dipakai waktu mendaftar."

// NormalizeAccount menghasilkan kunci pencocokan daftar undangan. Harus selaras dengan CHECK
// vip_accounts.account_key di migrasi 0004 dan normalizeAccount di frontend.
// "@" dan spasi di depan dibuang bersamaan, supaya "@ @budi" tidak menyisakan "@budi" yang ditolak CHECK.
// BOM ikut dibuang karena sering terbawa dari file CSV, dan trim() di JavaScript juga membuangnya.
func NormalizeAccount(s string) string {
	s = strings.TrimLeftFunc(s, func(r rune) bool { return r == '@' || r == '\ufeff' || unicode.IsSpace(r) })
	s = strings.TrimRightFunc(s, func(r rune) bool { return r == '\ufeff' || unicode.IsSpace(r) })
	return strings.ToLower(s)
}

// ValidateAccount untuk langkah pertama formulir: aturan yang sama dengan kolom nama akun pendaftar.
func ValidateAccount(raw string) (string, []FieldError) {
	var errs []FieldError
	add := func(field, msg string) {
		errs = append(errs, FieldError{Field: field, Message: msg})
	}

	account := strings.TrimSpace(raw)
	checkText(account, 50, "account_name", "Nama akun", add)
	// "@" saja lolos checkText, tapi kuncinya kosong dan tidak bisa dicocokkan.
	if len(errs) == 0 && NormalizeAccount(account) == "" {
		add("account_name", "Nama akun wajib diisi.")
	}
	return account, errs
}

// CheckAccount hanya petunjuk untuk tampilan formulir. Register mengambil keputusan ulang di bawah
// kunci event, karena di antara cek dan kirim nama itu bisa dinonaktifkan, dipindah, atau dipakai orang lain.
// Urutannya: tidak diundang, sudah dipakai (supaya Lihat kartu saya tetap ditawarkan kapan pun), baru jadwal batch.
func (s *Service) CheckAccount(ctx context.Context, account string) (AccountCheck, error) {
	q := sqlc.New(s.pool)
	inv, err := q.FindInvitedAccount(ctx, NormalizeAccount(account))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return AccountCheck{}, ErrNotInvited
	case err != nil:
		return AccountCheck{}, fmt.Errorf("cari nama undangan: %w", err)
	case inv.Used:
		return AccountCheck{}, ErrAccountTaken
	}
	all, err := schedules(ctx, q)
	if err != nil {
		return AccountCheck{}, err
	}
	_, closesAt, err := checkSchedules(all, s.Now())
	if err != nil {
		return AccountCheck{}, err
	}
	return AccountCheck{Tier: inv.Tier, ClosesAt: closesAt}, nil
}

type AccountCheck struct {
	Tier sqlc.InviteTier
	// Akhir menit batas konfirmasi batch, ditampilkan formulir di langkah 2.
	ClosesAt time.Time
}

// RegistrationType: di database dan API registrasi tetap 'solo' dan 'vip' (ditampilkan Regular dan VIP),
// supaya kartu yang sudah tersimpan di perangkat pengunjung tidak perlu diubah.
func RegistrationType(tier sqlc.InviteTier) sqlc.RegistrationType {
	if tier == sqlc.InviteTierVip {
		return sqlc.RegistrationTypeVip
	}
	return sqlc.RegistrationTypeSolo
}
