package registration

import (
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Batas yang diizinkan skema database (CHECK posisi 0 sampai 3). Batas yang sedang berlaku,
// event_config.max_guests_vip, dicek lagi di dalam transaksi pendaftaran.
const maxGuestsHard = 3

type AttendeeRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	// Username TikTok pendaftar utama. Diabaikan untuk tamu.
	AccountName string `json:"account_name"`
	// No HP pendaftar utama. Diabaikan untuk tamu.
	Phone string `json:"phone"`
	// Wajib untuk pendaftar utama dan tamu (migrasi 0019).
	Size string `json:"size"`
}

// Tipe Regular (solo) atau VIP tidak dikirim browser. Server menentukannya dari daftar VIP saat mendaftar.
type Request struct {
	Attendees      []AttendeeRequest `json:"attendees"`
	Consent        bool              `json:"consent"`
	IdempotencyKey string            `json:"idempotency_key"`
	// Honeypot: kolom tersembunyi di formulir. Bot pengisi otomatis biasanya ikut mengisinya.
	Website string `json:"website"`
}

type Attendee struct {
	FullName    string
	Email       string
	AccountName string
	// Format 628..., hanya pendaftar utama. Disimpan di registrations.phone, bukan di attendees.
	Phone string
	// Kosong untuk tamu lama.
	Size string
}

// Input adalah hasil validasi yang sudah bersih: spasi dipangkas, email huruf kecil.
type Input struct {
	Attendees      []Attendee
	IdempotencyKey uuid.UUID
}

// Field memakai path yang sama dengan body JSON, misalnya "attendees[1].email",
// supaya frontend bisa menaruh pesan tepat di bawah kolom yang salah.
type FieldError struct {
	Field   string
	Message string
}

func Validate(req Request) (Input, []FieldError) {
	var errs []FieldError
	add := func(field, msg string) {
		errs = append(errs, FieldError{Field: field, Message: msg})
	}

	// Pesan sengaja umum, supaya pembuat bot tidak tahu kolom mana yang menjebaknya.
	if strings.TrimSpace(req.Website) != "" {
		return Input{}, []FieldError{{Message: "Pendaftaran tidak bisa diproses."}}
	}

	var in Input
	key, err := uuid.Parse(req.IdempotencyKey)
	if err != nil {
		add("idempotency_key", "Muat ulang halaman, lalu coba kirim lagi.")
	} else {
		in.IdempotencyKey = key
	}

	if !req.Consent {
		add("consent", "Centang persetujuan penggunaan data untuk melanjutkan.")
	}

	n := len(req.Attendees)
	switch {
	case n == 0:
		add("attendees", "Isi data kamu.")
	case n > 1+maxGuestsHard:
		// Berhenti di sini supaya body dengan ribuan baris tidak ikut diperiksa satu per satu.
		add("attendees", fmt.Sprintf("Maksimal %d tamu.", maxGuestsHard))
		return Input{}, errs
	}

	for i, a := range req.Attendees {
		prefix := fmt.Sprintf("attendees[%d]", i)
		name := strings.TrimSpace(a.FullName)
		checkText(name, 100, prefix+".full_name", "Nama lengkap", add)

		// Tamu cukup nama lengkap. Email dan nama akun tamu diabaikan, termasuk dari formulir versi lama
		// yang masih terbuka di browser, dan disimpan NULL.
		var email, account, phone string
		if i == 0 {
			email = strings.ToLower(strings.TrimSpace(a.Email))
			account = CleanAccount(a.AccountName)
			checkText(account, 50, prefix+".account_name", "Username TikTok", add)
			// Username dicocokkan dengan daftar VIP dan dipakai mencegah daftar ganda, jadi kuncinya tidak boleh kosong.
			if account != "" && NormalizeAccount(account) == "" {
				add(prefix+".account_name", MsgUsernameNoKey)
			}
			if msg := emailProblem(email); msg != "" {
				add(prefix+".email", msg)
			}
			var msg string
			if phone, msg = NormalizePhone(a.Phone); msg != "" {
				add(prefix+".phone", msg)
			}
		}

		in.Attendees = append(in.Attendees, Attendee{
			// Registrasi baru: tamu ikut wajib size, sama dengan pendaftar utama.
			FullName: name, Email: email, AccountName: account, Phone: phone, Size: checkSize(a, true, prefix, add),
		})
	}

	if len(errs) > 0 {
		return Input{}, errs
	}
	return in, nil
}

// Size badan yang tersedia, sama dengan enum clothing_size di migrasi 0007.
var Sizes = []string{"S", "M", "L", "XL", "XXL"}

const msgSize = "Pilih size badan."

// checkSize: size harus salah satu Sizes (appreciation product dibagikan saat ticket exchange). required false
// hanya untuk tamu lewat CLI: tamu dari registrasi lama tidak punya size, jadi boleh tetap kosong.
func checkSize(a AttendeeRequest, required bool, prefix string, add func(string, string)) string {
	if a.Size == "" && !required {
		return ""
	}
	if !slices.Contains(Sizes, a.Size) {
		add(prefix+".size", msgSize)
	}
	return a.Size
}

const (
	MsgPhoneRequired = "No HP wajib diisi."
	MsgPhoneFormat   = "Format No HP belum benar, contoh: 0812 3456 7890."
)

// NormalizePhone menerima 08..., 628..., atau +628..., boleh berspasi atau bertanda hubung, dan mengembalikan
// 628... dengan 9 sampai 13 digit setelah 62. Pesan kedua kosong kalau lolos. Selaras dengan normalizePhone di
// frontend dan CHECK registrations.phone (migrasi 0020).
func NormalizePhone(raw string) (string, string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", MsgPhoneRequired
	}
	// Isian sepanjang ini pasti bukan nomor HP, jadi tidak perlu diproses lebih jauh.
	if len(s) > 24 {
		return "", MsgPhoneFormat
	}
	s = strings.NewReplacer(" ", "", "-", "").Replace(s)
	switch {
	case strings.HasPrefix(s, "+62"):
		s = s[3:]
	case strings.HasPrefix(s, "62"):
		s = s[2:]
	case strings.HasPrefix(s, "0"):
		s = s[1:]
	default:
		return "", MsgPhoneFormat
	}
	if len(s) < 9 || len(s) > 13 || s[0] != '8' || strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' }) {
		return "", MsgPhoneFormat
	}
	return "62" + s, ""
}

func checkText(v string, max int, field, label string, add func(string, string)) {
	switch {
	case v == "":
		add(field, label+" wajib diisi.")
	case !utf8.ValidString(v) || strings.ContainsFunc(v, unicode.IsControl):
		add(field, label+" berisi karakter yang tidak valid.")
	// Dihitung per karakter, bukan per byte, sama seperti varchar di Postgres.
	case utf8.RuneCountInString(v) > max:
		add(field, fmt.Sprintf("%s maksimal %d karakter.", label, max))
	}
}

func emailProblem(email string) string {
	const format = "Format email belum benar, contoh: nama@email.com."
	switch {
	case email == "":
		return "Email wajib diisi."
	case len(email) > 254:
		return "Email terlalu panjang."
	}

	addr, err := mail.ParseAddress(email)
	// ParseAddress juga menerima bentuk "Nama <email>". Yang diterima hanya alamat polos.
	if err != nil || addr.Address != email {
		return format
	}
	// Selaras dengan CHECK di database: domain harus punya titik.
	domain := email[strings.LastIndexByte(email, '@')+1:]
	if !strings.Contains(domain, ".") {
		return format
	}
	return ""
}

// ValidateAttendee memakai aturan yang sama dengan formulir, untuk jalur lain seperti CLI admin.
// primary menentukan apakah size wajib (pendaftar utama) atau boleh kosong (tamu, termasuk tamu lama tanpa size).
func ValidateAttendee(a AttendeeRequest, primary bool) (Attendee, []FieldError) {
	var errs []FieldError
	add := func(field, msg string) {
		errs = append(errs, FieldError{Field: field, Message: msg})
	}

	out := Attendee{
		FullName:    strings.TrimSpace(a.FullName),
		Email:       strings.ToLower(strings.TrimSpace(a.Email)),
		AccountName: CleanAccount(a.AccountName),
	}
	checkText(out.FullName, 100, "full_name", "Nama lengkap", add)
	// Tamu boleh tanpa email dan nama akun. Kalau admin mengisinya lewat CLI, formatnya tetap dicek.
	if primary || out.AccountName != "" {
		checkText(out.AccountName, 50, "account_name", "Nama akun", add)
	}
	if primary || out.Email != "" {
		if msg := emailProblem(out.Email); msg != "" {
			add("email", msg)
		}
	}
	out.Size = checkSize(a, primary, "", add)
	return out, errs
}
