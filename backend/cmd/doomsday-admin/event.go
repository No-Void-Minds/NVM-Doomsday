package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/eventcontent"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/timezone"
)

const (
	emptyValue = "(kosong)"
	timeLayout = "2006-01-02 15:04"
)

func eventCmd(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	q := sqlc.New(pool)
	switch {
	case len(args) == 1 && args[0] == "show":
		return eventShow(ctx, q)
	case len(args) == 3 && args[0] == "set" && args[1] == "--note":
		return eventSetNote(ctx, q, args[2])
	case len(args) == 3 && args[0] == "set":
		return eventSet(ctx, q, args[1], args[2])
	default:
		return errUsage
	}
}

func eventShow(ctx context.Context, q *sqlc.Queries) error {
	ev, err := q.GetEvent(ctx)
	if err != nil {
		return fmt.Errorf("ambil event: %w", err)
	}
	sum, err := q.CountSummary(ctx)
	if err != nil {
		return fmt.Errorf("hitung peserta: %w", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, f := range eventFields(ev) {
		fmt.Fprintf(w, "%s\t%s\n", f.name, f.value)
	}
	fmt.Fprintln(w, "\t")
	fmt.Fprintf(w, "terkonfirmasi\t%d peserta (%d registrasi Regular, %d VIP)\n",
		sum.ConfirmedAttendees, sum.RegularRegistrations, sum.VipRegistrations)
	fmt.Fprintf(w, "batal\t%d registrasi\n", sum.CancelledRegistrations)
	return w.Flush()
}

func eventSet(ctx context.Context, q *sqlc.Queries, name, value string) error {
	ev, err := q.GetEvent(ctx)
	if err != nil {
		return fmt.Errorf("ambil event: %w", err)
	}

	p := sqlc.UpdateEventParams{
		Title:         ev.Title,
		FilmTitle:     ev.FilmTitle,
		CinemaName:    ev.CinemaName,
		Address:       ev.Address,
		City:          ev.City,
		Studio:        ev.Studio,
		GatherAt:      ev.GatherAt,
		ShowAt:        ev.ShowAt,
		ShowUntil:     ev.ShowUntil,
		ExchangeAt:    ev.ExchangeAt,
		ExchangeUntil: ev.ExchangeUntil,
		MapUrl:        ev.MapUrl,
		MaxGuestsVip:  ev.MaxGuestsVip,
		IsOpen:        ev.IsOpen,
	}

	value = strings.TrimSpace(value)
	switch name {
	case "title":
		p.Title, err = requiredText(value)
	case "film_title":
		p.FilmTitle, err = requiredText(value)
	case "cinema_name":
		p.CinemaName, err = sharedText(value, eventcontent.MaxCinemaName, "Lokasi")
	case "address":
		p.Address, err = sharedText(value, eventcontent.MaxAddress, "Alamat")
	case "city":
		p.City = optionalText(value)
	case "studio":
		p.Studio = optionalText(value)
	case "gather_at":
		p.GatherAt, err = optionalTime(value)
	case "show_at":
		p.ShowAt, err = optionalTime(value)
		// Sama dengan exchange_at: CHECK tabel juga menolaknya, tapi pesannya umum.
		if err == nil && p.ShowAt == nil && p.ShowUntil != nil {
			err = errors.New("show_until masih terisi, kosongkan dulu dengan: event set show_until -")
		}
	case "show_until":
		p.ShowUntil, err = optionalTime(value)
	case "exchange_at":
		p.ExchangeAt, err = optionalTime(value)
		// CHECK tabel juga menolaknya, tapi pesannya umum. Di sini admin langsung tahu urutannya.
		if err == nil && p.ExchangeAt == nil && p.ExchangeUntil != nil {
			err = errors.New("exchange_until masih terisi, kosongkan dulu dengan: event set exchange_until -")
		}
	case "exchange_until":
		p.ExchangeUntil, err = optionalTime(value)
	case "map_url":
		p.MapUrl, err = sharedMapURL(value)
	case "max_guests_vip":
		var n int
		n, err = intInRange(value, 1, 3)
		p.MaxGuestsVip = int16(n)
	case "is_open":
		p.IsOpen, err = strconv.ParseBool(value)
	default:
		return fmt.Errorf("field %q tidak dikenal, lihat daftar field dengan: doomsday-admin", name)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	// Aturan urutan jam sama dengan form Detail acara di halaman admin.
	if errs := eventcontent.CheckOrder(p.GatherAt, p.ShowAt, p.ShowUntil, p.ExchangeAt, p.ExchangeUntil); len(errs) > 0 {
		return fmt.Errorf("%s: %s", name, errs[0].Message)
	}

	updated, err := q.UpdateEvent(ctx, p)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" {
		return errors.New("nilai ditolak aturan tabel, misalnya jam kumpul atau tukar kartu setelah jam tayang, atau akhir tukar kartu atau akhir acara tidak setelah mulainya")
	}
	if err != nil {
		return fmt.Errorf("simpan event: %w", err)
	}

	fmt.Printf("%s: %s  ->  %s\n", name, fieldValue(ev, name), fieldValue(updated, name))
	return nil
}

// eventSetNote: --note "" mengosongkan catatan, jadi footnote di kartu acara tidak tampil. Aturannya sama dengan halaman admin.
func eventSetNote(ctx context.Context, q *sqlc.Queries, value string) error {
	note, errs := eventcontent.ValidateNote(value)
	if len(errs) > 0 {
		return fmt.Errorf("event_note: %s", errs[0].Message)
	}
	ev, err := q.GetEvent(ctx)
	if err != nil {
		return fmt.Errorf("ambil event: %w", err)
	}
	updated, err := q.UpdateEventNote(ctx, note)
	if err != nil {
		return fmt.Errorf("simpan catatan acara: %w", err)
	}
	fmt.Printf("event_note: %s  ->  %s\n", showText(ev.EventNote), showText(updated.EventNote))
	return nil
}

type field struct{ name, value string }

func eventFields(ev sqlc.EventConfig) []field {
	return []field{
		{"title", ev.Title},
		{"film_title", ev.FilmTitle},
		{"cinema_name", showText(ev.CinemaName)},
		{"address", showText(ev.Address)},
		{"city", showText(ev.City)},
		{"studio", showText(ev.Studio)},
		{"gather_at", showTime(ev.GatherAt)},
		{"show_at", showTime(ev.ShowAt)},
		{"show_until", showTime(ev.ShowUntil)},
		{"exchange_at", showTime(ev.ExchangeAt)},
		{"exchange_until", showTime(ev.ExchangeUntil)},
		{"map_url", showText(ev.MapUrl)},
		{"max_guests_vip", strconv.Itoa(int(ev.MaxGuestsVip))},
		{"is_open", strconv.FormatBool(ev.IsOpen)},
		{"event_note", showText(ev.EventNote)},
	}
}

func fieldValue(ev sqlc.EventConfig, name string) string {
	for _, f := range eventFields(ev) {
		if f.name == name {
			return f.value
		}
	}
	return ""
}

func showText(s *string) string {
	if s == nil {
		return emptyValue
	}
	return *s
}

func showTime(t *time.Time) string {
	if t == nil {
		return emptyValue
	}
	return t.In(timezone.WIB).Format(timeLayout) + " WIB"
}

func requiredText(v string) (string, error) {
	if v == "" || v == "-" {
		return "", errors.New("tidak boleh kosong")
	}
	return v, nil
}

func optionalText(v string) *string {
	if v == "" || v == "-" {
		return nil
	}
	return &v
}

func optionalTime(v string) (*time.Time, error) {
	if v == "" || v == "-" {
		return nil, nil
	}
	t, err := time.ParseInLocation(timeLayout, v, timezone.WIB)
	if err != nil {
		return nil, errors.New(`format harus "YYYY-MM-DD HH:MM", contoh "2026-12-18 19:00"`)
	}
	return &t, nil
}

// sharedText dan sharedMapURL memakai validasi yang sama dengan halaman admin. "-" berarti dikosongkan.
func sharedText(v string, max int, label string) (*string, error) {
	if v == "-" {
		return nil, nil
	}
	s, msg := eventcontent.OptionalText(v, max, label)
	if msg != "" {
		return nil, errors.New(msg)
	}
	return s, nil
}

func sharedMapURL(v string) (*string, error) {
	if v == "-" {
		return nil, nil
	}
	s, msg := eventcontent.MapURL(v)
	if msg != "" {
		return nil, errors.New(msg)
	}
	return s, nil
}

func intInRange(v string, min, max int) (int, error) {
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("harus angka %d sampai %d", min, max)
	}
	return n, nil
}
