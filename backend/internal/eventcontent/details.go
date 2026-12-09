package eventcontent

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/timezone"
)

// Batas isi kartu acara. Kolomnya text tanpa batas, jadi batas ini hanya dijaga aplikasi (CLI dan admin).
const (
	MaxCinemaName = 100
	MaxAddress    = 300
	MaxMapURL     = 500
)

// DetailsInput: isi form Detail acara apa adanya. Tanggal "YYYY-MM-DD" dan jam "HH:MM" dalam WIB, sama dengan
// nilai input date dan time di browser. String kosong berarti dikosongkan.
type DetailsInput struct {
	CinemaName    string `json:"cinema_name"`
	Address       string `json:"address"`
	MapURL        string `json:"map_url"`
	Date          string `json:"date"`
	ShowAt        string `json:"show_at"`
	ShowUntil     string `json:"show_until"`
	ExchangeAt    string `json:"exchange_at"`
	ExchangeUntil string `json:"exchange_until"`
	EventNote     string `json:"event_note"`
}

// DetailsFromConfig mengisi form dari data tersimpan. Tanggal diambil dari jam tayang, atau dari ticket exchange
// kalau jam tayang belum diisi.
func DetailsFromConfig(ev sqlc.EventConfig) DetailsInput {
	text := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	clock := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.In(timezone.WIB).Format("15:04")
	}
	date := ""
	if day := firstTime(ev.ShowAt, ev.ExchangeAt); day != nil {
		date = day.In(timezone.WIB).Format("2006-01-02")
	}
	return DetailsInput{
		CinemaName:    text(ev.CinemaName),
		Address:       text(ev.Address),
		MapURL:        text(ev.MapUrl),
		Date:          date,
		ShowAt:        clock(ev.ShowAt),
		ShowUntil:     clock(ev.ShowUntil),
		ExchangeAt:    clock(ev.ExchangeAt),
		ExchangeUntil: clock(ev.ExchangeUntil),
		EventNote:     text(ev.EventNote),
	}
}

func firstTime(ts ...*time.Time) *time.Time {
	for _, t := range ts {
		if t != nil {
			return t
		}
	}
	return nil
}

// ValidateDetails memeriksa form Detail acara. Semua jam memakai tanggal yang sama, karena kartu acara hanya
// menampilkan satu tanggal. gatherAt (jam kumpul, hanya diubah lewat CLI) ikut dicek urutannya.
func ValidateDetails(in DetailsInput, gatherAt *time.Time) (sqlc.UpdateEventDetailsParams, []registration.FieldError) {
	var errs []registration.FieldError
	add := func(field, msg string) {
		errs = append(errs, registration.FieldError{Field: field, Message: msg})
	}
	var p sqlc.UpdateEventDetailsParams
	var msg string
	if p.CinemaName, msg = OptionalText(in.CinemaName, MaxCinemaName, "Lokasi"); msg != "" {
		add("cinema_name", msg)
	}
	if p.Address, msg = OptionalText(in.Address, MaxAddress, "Alamat"); msg != "" {
		add("address", msg)
	}
	if p.MapUrl, msg = MapURL(in.MapURL); msg != "" {
		add("map_url", msg)
	}
	note, noteErrs := ValidateNote(in.EventNote)
	errs = append(errs, noteErrs...)
	p.EventNote = note

	var day time.Time
	var err error
	date := strings.TrimSpace(in.Date)
	if date != "" {
		if day, err = time.ParseInLocation("2006-01-02", date, timezone.WIB); err != nil {
			add("date", "Format tanggal harus YYYY-MM-DD.")
			return p, errs
		}
	}
	clock := func(field, v string) *time.Time {
		v = strings.TrimSpace(v)
		if v == "" {
			return nil
		}
		t, err := time.ParseInLocation("15:04", v, timezone.WIB)
		switch {
		case err != nil:
			add(field, "Format jam harus HH:MM.")
		case date == "":
			add("date", "Isi tanggal dulu.")
		default:
			at := time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, timezone.WIB)
			return &at
		}
		return nil
	}
	p.ShowAt = clock("show_at", in.ShowAt)
	p.ShowUntil = clock("show_until", in.ShowUntil)
	p.ExchangeAt = clock("exchange_at", in.ExchangeAt)
	p.ExchangeUntil = clock("exchange_until", in.ExchangeUntil)
	if len(errs) == 0 {
		errs = CheckOrder(gatherAt, p.ShowAt, p.ShowUntil, p.ExchangeAt, p.ExchangeUntil)
	}
	return p, errs
}

// CheckOrder: aturan urutan jam yang sama dengan CHECK di tabel event_config, tapi dengan pesan per field.
// Dipakai CLI dan halaman admin.
func CheckOrder(gather, show, showUntil, exchange, exchangeUntil *time.Time) []registration.FieldError {
	var errs []registration.FieldError
	add := func(field, msg string) {
		errs = append(errs, registration.FieldError{Field: field, Message: msg})
	}
	if showUntil != nil {
		if show == nil {
			add("show_until", "Isi waktu mulai acara dulu.")
		} else if !showUntil.After(*show) {
			add("show_until", "Waktu selesai harus setelah waktu mulai.")
		}
	}
	if exchangeUntil != nil {
		if exchange == nil {
			add("exchange_until", "Isi jam mulai Ticket Exchange dulu.")
		} else if !exchangeUntil.After(*exchange) {
			add("exchange_until", "Ticket Exchange selesai harus setelah mulainya.")
		}
	}
	if exchange != nil && show != nil && exchange.After(*show) {
		add("exchange_at", "Ticket Exchange harus mulai sebelum atau tepat saat acara mulai.")
	}
	if gather != nil && show != nil && gather.After(*show) {
		add("show_at", fmt.Sprintf("Waktu mulai tidak boleh sebelum jam kumpul (%s WIB).",
			gather.In(timezone.WIB).Format("2006-01-02 15:04")))
	}
	return errs
}

// OptionalText: kosong berarti nil. Pesan kedua berisi masalahnya (kosong kalau lolos), untuk CLI dan admin.
func OptionalText(raw string, max int, label string) (*string, string) {
	v := strings.TrimSpace(raw)
	var msg string
	checkText(v, max, "", label, false, func(_, m string) { msg = m })
	if msg != "" || v == "" {
		return nil, msg
	}
	return &v, ""
}

// MapURL: hanya https ke Google Maps, karena link ini dibuka pengunjung dari kartu acara.
func MapURL(raw string) (*string, string) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return nil, ""
	}
	if len(v) > MaxMapURL {
		return nil, fmt.Sprintf("Link Google Maps maksimal %d karakter.", MaxMapURL)
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, "Link Google Maps harus diawali https://."
	}
	if !isGoogleMaps(u) {
		return nil, "Link harus dari Google Maps, misalnya https://maps.app.goo.gl/... atau https://www.google.com/maps/..."
	}
	return &v, ""
}

func isGoogleMaps(u *url.URL) bool {
	if u.User != nil || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "maps.google.com", "maps.google.co.id", "maps.app.goo.gl":
		return true
	case "goo.gl", "google.com", "www.google.com", "google.co.id", "www.google.co.id":
		return u.Path == "/maps" || strings.HasPrefix(u.Path, "/maps/")
	}
	return false
}
