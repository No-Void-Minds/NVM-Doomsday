package registration

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"
	"unicode"
)

// ErrAccountTaken: nama akun undangan sudah dipakai registrasi lain yang belum batal.
var ErrAccountTaken = errors.New("nama akun sudah dipakai")

// ErrNotInvited: nama akun tidak ada di daftar Regular maupun VIP, atau sudah dinonaktifkan.
var ErrNotInvited = errors.New("nama akun tidak ada di daftar undangan")

// Daftar tim campuran @username dan nama profil, jadi pendaftar diarahkan mencoba bentuk lainnya. Pesan sama untuk
// semua yang tidak cocok, supaya tidak membocorkan ada tidaknya nama yang mirip.
const MsgNotInvited = "Nama akun belum ketemu di daftar undangan. Coba isi @username tanpa salah ketik, atau pakai nama profil kamu. Masih belum bisa? Hubungi admin NVM."

// ErrAmbiguous: kunci persis tidak ketemu, dan kunci longgar cocok dengan lebih dari satu nama aktif.
var ErrAmbiguous = errors.New("nama akun cocok dengan lebih dari satu nama undangan")

// Tidak menyebut nama-nama yang mirip, supaya isi daftar undangan tidak bocor.
const MsgAmbiguous = "Ada lebih dari satu nama yang mirip. Tulis @username persis, termasuk titik atau garis bawahnya."

// Dipakai API dan frontend. Pemilik akun bisa melihat kartunya lagi lewat /api/registrations/lookup.
const MsgAccountTaken = "Nama akun ini sudah terdaftar. Kalau ini nama akunmu, lihat kartumu dengan email yang dipakai waktu mendaftar."

// NormalizeAccount menghasilkan kunci pencocokan daftar undangan dari nama tampilan TikTok ("AREZ  store°"):
// huruf kotak dan bulat hitam dipetakan ke A sampai Z, lalu Unicode NFKC (huruf gaya seperti 𝓐 dan huruf lebar
// seperti Ａ jadi huruf biasa), huruf kecil, lalu hanya huruf, angka, titik, dan garis bawah yang disisakan.
// Titik dan garis bawah bagian dari @username TikTok ("fredi.praseptio" dan "fredi_praseptio" akun berbeda).
// Spasi, @, °, emoji, dan simbol lain dibuang. Harus selaras dengan migrasi 0016 dan normalizeAccount di frontend.
func NormalizeAccount(s string) string {
	s = strings.Map(enclosedToASCII, CleanAccount(s))
	s = strings.ToLower(norm.NFKC.String(s))
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '.' || r == '_' {
			return r
		}
		return -1
	}, s)
}

// LooseKey: kunci longgar dari kunci NormalizeAccount, tanpa titik dan garis bawah, jadi "Iben M.D." dan "iben_md"
// sama-sama "ibenmd". Harus selaras dengan kolom generated loose_key (migrasi 0017) dan looseAccount di frontend.
func LooseKey(key string) string {
	return strings.NewReplacer(".", "", "_", "").Replace(key)
}

// findInvited mencocokkan nama dua lapis: kunci persis dulu, lalu kunci longgar hanya di nama aktif.
// Kunci persis yang ketemu tapi nonaktif berhenti di situ sebagai tidak diundang, supaya tidak jatuh ke akun lain
// yang kebetulan mirip. Kunci longgar yang cocok dengan lebih dari satu nama ditolak sebagai ambigu.
func findInvited(ctx context.Context, q *sqlc.Queries, account string) (sqlc.FindInvitedAccountRow, error) {
	key := NormalizeAccount(account)
	inv, err := q.FindInvitedAccount(ctx, key)
	switch {
	case err == nil && !inv.IsActive:
		return inv, ErrNotInvited
	case err == nil:
		return inv, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return inv, fmt.Errorf("cari nama undangan: %w", err)
	}
	// Kunci seperti "_." punya kunci longgar kosong, yang tidak boleh dicocokkan dengan apa pun.
	loose := LooseKey(key)
	if loose == "" {
		return inv, ErrNotInvited
	}
	rows, err := q.FindInvitedAccountsLoose(ctx, loose)
	if err != nil {
		return inv, fmt.Errorf("cari nama undangan longgar: %w", err)
	}
	switch len(rows) {
	case 0:
		return inv, ErrNotInvited
	case 1:
		return sqlc.FindInvitedAccountRow(rows[0]), nil
	}
	return inv, ErrAmbiguous
}

// NFKC tidak menguraikan huruf kotak dan bulat hitam (U+1F150 sampai U+1F169, U+1F170 sampai U+1F189).
func enclosedToASCII(r rune) rune {
	switch {
	case r >= 0x1F150 && r <= 0x1F169:
		return 'A' + r - 0x1F150
	case r >= 0x1F170 && r <= 0x1F189:
		return 'A' + r - 0x1F170
	}
	return r
}

// Link profil yang ditempel, dengan atau tanpa https, www, dan query: tiktok.com/@username?lang=id.
var profileLink = regexp.MustCompile(`(?i)^(?:https?://)?(?:www\.|m\.)?tiktok\.com/@([^/?#\s]+)`)

// CleanAccount merapikan isian sebelum disimpan dan dinormalisasi: spasi di tepi dipangkas, dan link profil
// TikTok diambil bagian @username-nya saja. "@" di depan tetap disimpan supaya nama tampil seperti diketik,
// tapi tidak ikut kunci karena NormalizeAccount hanya menyisakan huruf, angka, titik, dan garis bawah.
func CleanAccount(s string) string {
	s = strings.TrimSpace(s)
	if m := profileLink.FindStringSubmatch(s); m != nil {
		return "@" + m[1]
	}
	return s
}

// MsgAccountNoKey: nama yang isinya hanya simbol atau emoji tidak punya kunci untuk dicocokkan.
const MsgAccountNoKey = "Nama akun harus berisi huruf atau angka, bukan hanya simbol atau emoji."

// ValidateAccount untuk langkah pertama formulir: aturan yang sama dengan kolom nama akun pendaftar.
func ValidateAccount(raw string) (string, []FieldError) {
	var errs []FieldError
	add := func(field, msg string) {
		errs = append(errs, FieldError{Field: field, Message: msg})
	}

	account := CleanAccount(raw)
	checkText(account, 50, "account_name", "Nama akun", add)
	// Simbol atau emoji saja lolos checkText, tapi kuncinya kosong dan tidak bisa dicocokkan.
	if len(errs) == 0 && NormalizeAccount(account) == "" {
		add("account_name", MsgAccountNoKey)
	}
	return account, errs
}

// CheckAccount hanya petunjuk untuk tampilan formulir. Register mengambil keputusan ulang di bawah
// kunci event, karena di antara cek dan kirim nama itu bisa dinonaktifkan, dipindah, atau dipakai orang lain.
// Urutannya: tidak diundang, sudah dipakai (supaya Lihat kartu saya tetap ditawarkan kapan pun), baru jadwal batch.
func (s *Service) CheckAccount(ctx context.Context, account string) (AccountCheck, error) {
	q := sqlc.New(s.pool)
	inv, err := findInvited(ctx, q, account)
	switch {
	case err != nil:
		return AccountCheck{}, err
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
