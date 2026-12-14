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
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	AccountName string `json:"account_name"`
	// Hanya untuk pendaftar utama. Tamu yang mengirimnya ditolak.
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
	// Kosong untuk tamu.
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
		var email, account string
		if i == 0 {
			email = strings.ToLower(strings.TrimSpace(a.Email))
			account = CleanAccount(a.AccountName)
			checkText(account, 50, prefix+".account_name", "Nama akun", add)
			// Nama akun pendaftar dicocokkan dengan daftar VIP, jadi kuncinya tidak boleh kosong.
			if account != "" && NormalizeAccount(account) == "" {
				add(prefix+".account_name", MsgAccountNoKey)
			}
			if msg := emailProblem(email); msg != "" {
				add(prefix+".email", msg)
			}
		}

		in.Attendees = append(in.Attendees, Attendee{
			// Registrasi baru: tamu ikut wajib size, sama dengan pendaftar utama.
			FullName: name, Email: email, AccountName: account, Size: checkSize(a, OpenSizes, true, prefix, add),
		})
	}

	if len(errs) > 0 {
		return Input{}, errs
	}
	return in, nil
}

// Semua size di enum clothing_size (migrasi 0007). Dipakai rekap dan CLI admin, supaya registrasi lama dengan
// S atau XXL tetap valid dan terhitung.
var Sizes = []string{"S", "M", "L", "XL", "XXL"}

// Size yang masih bisa dipilih untuk registrasi baru. S dan XXL sudah tidak tersedia.
var OpenSizes = []string{"M", "L", "XL"}

const msgSize = "Pilih size badan."

// checkSize: size harus salah satu dari allowed (appreciation product dibagikan saat ticket exchange). required false
// hanya untuk tamu lewat CLI: tamu dari registrasi lama tidak punya size, jadi boleh tetap kosong.
func checkSize(a AttendeeRequest, allowed []string, required bool, prefix string, add func(string, string)) string {
	if a.Size == "" && !required {
		return ""
	}
	if !slices.Contains(allowed, a.Size) {
		add(prefix+".size", msgSize)
	}
	return a.Size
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
	// Data yang sudah ada boleh tetap S atau XXL.
	out.Size = checkSize(a, Sizes, primary, "", add)
	return out, errs
}
