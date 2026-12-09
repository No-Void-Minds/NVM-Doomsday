// Package eventcontent mengelola isi halaman undangan yang diubah admin: catatan acara dan rundown.
package eventcontent

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Batas sama dengan kolom dan CHECK migrasi 0018, dan dengan validasi di frontend.
const (
	MaxItems     = 12
	MaxTimeLabel = 40
	MaxTitle     = 120
	MaxNote      = 160
)

type Item struct {
	TimeLabel string
	Title     string
	Highlight bool
}

// ValidateItems merapikan spasi di tepi dan memeriksa batas. Error per kolom memakai nama field
// items[i].time_label dan items[i].title, supaya admin melihat pesannya di dekat isian yang salah.
func ValidateItems(in []Item) ([]Item, []registration.FieldError) {
	var errs []registration.FieldError
	add := func(field, msg string) {
		errs = append(errs, registration.FieldError{Field: field, Message: msg})
	}
	if len(in) > MaxItems {
		add("items", fmt.Sprintf("Rundown maksimal %d baris.", MaxItems))
		return nil, errs
	}
	out := make([]Item, len(in))
	highlights := 0
	for i, it := range in {
		it.TimeLabel = strings.TrimSpace(it.TimeLabel)
		it.Title = strings.TrimSpace(it.Title)
		checkText(it.TimeLabel, MaxTimeLabel, fmt.Sprintf("items[%d].time_label", i), "Waktu", true, add)
		checkText(it.Title, MaxTitle, fmt.Sprintf("items[%d].title", i), "Judul", true, add)
		if it.Highlight {
			highlights++
		}
		out[i] = it
	}
	if highlights > 1 {
		add("items", "Pilih paling banyak satu baris highlight.")
	}
	return out, errs
}

// ValidateNote: kosong berarti catatan dihapus (nil), jadi footnote di kartu acara tidak tampil.
func ValidateNote(raw string) (*string, []registration.FieldError) {
	var errs []registration.FieldError
	note := strings.TrimSpace(raw)
	checkText(note, MaxNote, "event_note", "Catatan acara", false, func(field, msg string) {
		errs = append(errs, registration.FieldError{Field: field, Message: msg})
	})
	if len(errs) > 0 || note == "" {
		return nil, errs
	}
	return &note, nil
}

func checkText(v string, max int, field, label string, required bool, add func(string, string)) {
	switch {
	case v == "" && required:
		add(field, label+" wajib diisi.")
	case !utf8.ValidString(v) || strings.ContainsFunc(v, unicode.IsControl):
		add(field, label+" berisi karakter yang tidak valid.")
	// Per karakter, sama seperti varchar di Postgres.
	case utf8.RuneCountInString(v) > max:
		add(field, fmt.Sprintf("%s maksimal %d karakter.", label, max))
	}
}

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// ReplaceRundown menyimpan seluruh rundown dalam satu transaksi: hapus semua lalu isi ulang sesuai urutan kiriman.
// Item harus sudah lolos ValidateItems. CHECK dan index unik di database tetap jadi jaring terakhir.
func (s *Service) ReplaceRundown(ctx context.Context, items []Item) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi rundown: %w", err)
	}
	defer tx.Rollback(ctx)
	q := sqlc.New(tx)
	if err := q.DeleteRundownItems(ctx); err != nil {
		return fmt.Errorf("hapus rundown: %w", err)
	}
	for i, it := range items {
		if err := q.InsertRundownItem(ctx, sqlc.InsertRundownItemParams{
			SortOrder: int16(i + 1),
			TimeLabel: it.TimeLabel,
			Title:     it.Title,
			Highlight: it.Highlight,
		}); err != nil {
			return fmt.Errorf("simpan baris rundown %d: %w", i+1, err)
		}
	}
	return tx.Commit(ctx)
}
