// Package invite mengelola daftar undangan: nama akun Regular dan VIP. Hanya nama aktif di salah satu daftar
// yang bisa mendaftar, dan tier-nya menentukan tipe registrasi.
package invite

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Satu kali tempel dari Excel. Lebih dari ini kemungkinan besar seluruh sheet ikut tersalin.
const MaxBatch = 500

var (
	ErrNotFound = errors.New("nama akun tidak ada di daftar undangan")
	ErrTooMany  = fmt.Errorf("maksimal %d nama sekali tambah", MaxBatch)
	ErrInUse    = errors.New("nama ini sedang dipakai registrasi aktif, jadi tidak bisa dipindah. Batalkan registrasinya dulu")
	ErrSameTier = errors.New("nama ini sudah ada di daftar itu")
)

type Account struct {
	ID     uuid.UUID
	Name   string
	Tier   sqlc.InviteTier
	Active bool
	// Kosong kalau nama ini belum dipakai registrasi yang belum batal.
	RegistrationCode string
	CreatedAt        time.Time
}

type Rejected struct {
	Name    string
	Message string
}

// Similar: nama baru yang tetap ditambahkan, tapi kunci longgarnya sama dengan nama lain di daftar. Pendaftar yang
// menulis tanpa titik atau garis bawah akan ditolak sebagai ambigu, jadi tim perlu tahu.
type Similar struct {
	Name   string
	Others []string
}

type AddReport struct {
	Added       []string
	Reactivated []string
	Existing    []string
	Rejected    []Rejected
	Similar     []Similar
}

// ParseTier untuk input dari CLI dan API. Kosong tidak diterima, supaya nama tidak masuk daftar yang salah.
func ParseTier(s string) (sqlc.InviteTier, bool) {
	switch t := sqlc.InviteTier(strings.ToLower(strings.TrimSpace(s))); t {
	case sqlc.InviteTierRegular, sqlc.InviteTierVip:
		return t, true
	}
	return "", false
}

// Label untuk pesan ke admin: "Regular" atau "VIP".
func Label(t sqlc.InviteTier) string {
	if t == sqlc.InviteTierVip {
		return "VIP"
	}
	return "Regular"
}

type Service struct {
	q *sqlc.Queries
	// Jam untuk status batch di halaman admin. Diganti di test, sama seperti registration.Service.Now.
	Now func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{q: sqlc.New(pool), Now: time.Now}
}

func (s *Service) List(ctx context.Context) ([]Account, error) {
	rows, err := s.q.ListInvitedAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar undangan: %w", err)
	}
	out := make([]Account, len(rows))
	for i, r := range rows {
		out[i] = Account{
			ID:               r.ID,
			Name:             r.AccountName,
			Tier:             r.Tier,
			Active:           r.IsActive,
			RegistrationCode: r.RegistrationCode,
			CreatedAt:        r.CreatedAt,
		}
	}
	return out, nil
}

// Add memproses nama satu per satu tanpa satu transaksi besar, supaya satu baris salah dari Excel
// tidak menggagalkan nama lain. Laporannya memberi tahu admin baris mana yang perlu diperbaiki.
func (s *Service) Add(ctx context.Context, tier sqlc.InviteTier, names []string) (AddReport, error) {
	rep := AddReport{Added: []string{}, Reactivated: []string{}, Existing: []string{}, Rejected: []Rejected{}, Similar: []Similar{}}
	if len(names) > MaxBatch {
		return rep, ErrTooMany
	}

	// Kunci ke nama pertama yang memakainya di tempelan ini.
	seen := make(map[string]string, len(names))
	for _, raw := range names {
		// Baris kosong wajar ada di tempelan Excel.
		if strings.TrimSpace(raw) == "" {
			continue
		}
		name, errs := registration.ValidateAccount(raw)
		if len(errs) > 0 {
			rep.Rejected = append(rep.Rejected, Rejected{Name: strings.TrimSpace(raw), Message: errs[0].Message})
			continue
		}
		key := registration.NormalizeAccount(name)
		if first, dup := seen[key]; dup {
			// Nama yang sama diketik dua kali dilewati. Nama berbeda dengan kunci sama ditolak, supaya tim bisa cek.
			if !sameName(first, name) {
				rep.Rejected = append(rep.Rejected, Rejected{Name: name, Message: collision(first)})
			}
			continue
		}
		seen[key] = name

		cur, err := s.q.GetInvitedAccountByKey(ctx, key)
		switch {
		case err == nil && !sameName(cur.AccountName, name):
			rep.Rejected = append(rep.Rejected, Rejected{
				Name:    name,
				Message: fmt.Sprintf("%s Sudah ada di daftar %s.", collision(cur.AccountName), Label(cur.Tier)),
			})
		case err == nil && cur.Tier != tier:
			// Satu nama hanya di satu daftar. Memindah harus disengaja lewat aksi pindah, bukan lewat tambah.
			rep.Rejected = append(rep.Rejected, Rejected{
				Name:    cur.AccountName,
				Message: fmt.Sprintf("Sudah ada di daftar %s.", Label(cur.Tier)),
			})
		case err == nil && cur.IsActive:
			rep.Existing = append(rep.Existing, cur.AccountName)
		case err == nil:
			if _, err := s.q.SetInvitedAccountActive(ctx, sqlc.SetInvitedAccountActiveParams{ID: cur.ID, IsActive: true}); err != nil {
				return rep, fmt.Errorf("aktifkan %q: %w", cur.AccountName, err)
			}
			rep.Reactivated = append(rep.Reactivated, cur.AccountName)
		case errors.Is(err, pgx.ErrNoRows):
			_, err := s.q.InsertInvitedAccount(ctx, sqlc.InsertInvitedAccountParams{AccountName: name, AccountKey: key, Tier: tier})
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				// Masuk lebih dulu lewat jalur lain di saat yang sama.
				rep.Existing = append(rep.Existing, name)
			case isCheckViolation(err):
				// Jaring terakhir kalau normalisasi Go dan CHECK database berbeda pendapat, misalnya soal huruf kecil
				// untuk huruf non-Latin. Satu nama ditolak, nama lain di tempelan yang sama tetap masuk.
				rep.Rejected = append(rep.Rejected, Rejected{Name: name, Message: "Nama akun berisi karakter yang tidak didukung."})
			case err != nil:
				return rep, fmt.Errorf("tambah %q: %w", name, err)
			default:
				rep.Added = append(rep.Added, name)
				others, err := s.q.ListSimilarInvitedAccounts(ctx, sqlc.ListSimilarInvitedAccountsParams{
					LooseKey: registration.LooseKey(key), AccountKey: key,
				})
				if err != nil {
					return rep, fmt.Errorf("cek nama mirip %q: %w", name, err)
				}
				if len(others) > 0 {
					rep.Similar = append(rep.Similar, Similar{Name: name, Others: others})
				}
			}
		default:
			return rep, fmt.Errorf("cek %q: %w", name, err)
		}
	}
	return rep, nil
}

// Menonaktifkan nama yang sudah dipakai tidak mengubah registrasinya: tetap berlaku sampai admin membatalkannya.
func (s *Service) SetActive(ctx context.Context, id uuid.UUID, active bool) (Account, error) {
	row, err := s.q.SetInvitedAccountActive(ctx, sqlc.SetInvitedAccountActiveParams{ID: id, IsActive: active})
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("ubah status nama undangan: %w", err)
	}
	return toAccount(row), nil
}

// Move memindah nama ke daftar lain. Ditolak kalau nama sedang dipakai registrasi aktif, karena tipe
// registrasi itu sudah terkunci saat mendaftar.
func (s *Service) Move(ctx context.Context, id uuid.UUID, tier sqlc.InviteTier) (Account, error) {
	cur, err := s.q.GetInvitedAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("cari nama undangan: %w", err)
	}
	if cur.Tier == tier {
		return Account{}, ErrSameTier
	}
	row, err := s.q.MoveInvitedAccount(ctx, sqlc.MoveInvitedAccountParams{ID: id, Tier: tier})
	// Tidak ada baris kembali berarti nama ini dipakai registrasi aktif (lihat MoveInvitedAccount).
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrInUse
	}
	if err != nil {
		return Account{}, fmt.Errorf("pindah daftar: %w", err)
	}
	return toAccount(row), nil
}

// ByName untuk CLI, yang memakai nama akun, bukan ID.
func (s *Service) ByName(ctx context.Context, name string) (uuid.UUID, error) {
	cur, err := s.q.GetInvitedAccountByKey(ctx, registration.NormalizeAccount(name))
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("cari nama undangan: %w", err)
	}
	return cur.ID, nil
}

func toAccount(r sqlc.InvitedAccount) Account {
	return Account{ID: r.ID, Name: r.AccountName, Tier: r.Tier, Active: r.IsActive, CreatedAt: r.CreatedAt}
}

func isCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514"
}

// sameName: nama yang sama selain huruf besar dan spasi, misalnya "SATU" dan "satu". Kunci yang sama dari nama
// berbeda ("AREZ store" dan "@arez store") dianggap bentrok, bukan nama yang sudah ada.
func sameName(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

func collision(existing string) string {
	return fmt.Sprintf("Bentrok dengan %q: kunci pencocokannya sama.", existing)
}
