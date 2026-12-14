//go:build integration

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/testdb"
)

// runCLI memanggil run seperti main, dengan stdout ditangkap. Perintah CLI mencetak langsung ke os.Stdout.
func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	out := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		out <- string(b)
	}()
	runErr := run(context.Background(), args)
	w.Close()
	os.Stdout = old
	return <-out, runErr
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		io.WriteString(w, input)
		w.Close()
	}()
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = old })
}

const testBatch = "Batch uji"

type cliEnv struct {
	*testdb.Env
	svc *registration.Service
}

func setupCLI(t *testing.T) cliEnv {
	t.Helper()
	env := testdb.Setup(t)
	env.Reset(t)
	// CLI login sebagai doomsday_app, sama seperti di container produksi.
	t.Setenv("DATABASE_URL", env.AppURL)
	// Batch uji dengan jadwal sangat lebar: selalu terbuka dengan jam nyata, yang dipakai CLI.
	env.Exec(t, `INSERT INTO invite_batches (name, opens_at, closes_at) VALUES ($1, '2000-01-01 00:00+07', '2100-01-01 00:00+07')`, testBatch)
	return cliEnv{Env: env, svc: registration.NewService(env.AppPool(t))}
}

// Nama pendaftar utama yang belum ada di daftar mana pun otomatis masuk daftar Regular.
func (e cliEnv) register(t *testing.T, people ...registration.AttendeeRequest) registration.Result {
	t.Helper()
	e.invite(t, people[0].AccountName, "regular")
	// Size wajib untuk pendaftar utama dan, sejak migrasi 0019, untuk tamu.
	for i := range people {
		if people[i].Size == "" {
			people[i].Size = "M"
		}
	}
	// No HP wajib untuk pendaftar utama sejak migrasi 0020.
	if people[0].Phone == "" {
		people[0].Phone = "081234567890"
	}
	in, errs := registration.Validate(registration.Request{Attendees: people, Consent: true, IdempotencyKey: uuid.NewString()})
	if len(errs) > 0 {
		t.Fatalf("data uji tidak valid: %v", errs)
	}
	res, err := e.svc.Register(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// invite memasukkan nama ke daftar. Batch uji (selalu terbuka) sudah dibuat setupCLI. Nama yang sudah ada di daftar mana pun tidak diubah.
func (e cliEnv) invite(t *testing.T, name, tier string) {
	t.Helper()
	e.Exec(t, `INSERT INTO invited_accounts (account_name, account_key, tier)
		VALUES ($1, $2, $3) ON CONFLICT (account_key) DO NOTHING`, name, registration.NormalizeAccount(name), tier)
}

func person(name string) registration.AttendeeRequest {
	return registration.AttendeeRequest{FullName: name, Email: name + "@email.com", AccountName: name}
}

// Lebar kolom tabwriter bergantung isi terpanjang, jadi spasi dirapatkan dulu sebelum dicocokkan.
func mustContain(t *testing.T, out string, parts ...string) {
	t.Helper()
	flat := strings.Join(strings.Fields(out), " ")
	for _, p := range parts {
		if !strings.Contains(flat, strings.Join(strings.Fields(p), " ")) {
			t.Errorf("keluaran tidak memuat %q:\n%s", p, out)
		}
	}
}

func wantErr(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Errorf("error = %v, mau memuat %q", err, contains)
	}
}

func TestCLI_PemakaianSalah(t *testing.T) {
	setupCLI(t)
	for _, args := range [][]string{
		nil, {"tidak-ada"}, {"event"}, {"event", "set", "is_open"}, {"vip"}, {"vip", "list", "x"},
		{"vip", "add"}, {"vip", "off"}, {"promote", "NVM-DD-ABC234"}, {"cancel", "a", "b"}, {"rename", "NVM-DD-ABC234", "0"},
		{"invite"}, {"invite", "list", "x"}, {"invite", "add", "--tier"}, {"invite", "move", "budi"},
		{"invite", "on"}, {"vip", "move", "budi"}, {"batch"}, {"batch", "list", "x"}, {"batch", "add"},
		{"batch", "set", "Batch uji", "opens_at"}, {"invite", "move-batch", "budi"}, {"vip", "move-batch", "a", "b"},
	} {
		if _, err := runCLI(t, args...); !errors.Is(err, errUsage) {
			t.Errorf("%v: error = %v, mau errUsage", args, err)
		}
	}
}

func TestCLI_TanpaDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	_, err := runCLI(t, "event", "show")
	wantErr(t, err, "DATABASE_URL belum diisi")
}

func TestCLI_HashPassword(t *testing.T) {
	withStdin(t, "sandi-admin-panjang\r\n")
	out, err := runCLI(t, "hash-password")
	if err != nil {
		t.Fatal(err)
	}
	hash := []byte(strings.TrimSpace(out))
	if cost, err := bcrypt.Cost(hash); err != nil || cost != 12 {
		t.Errorf("cost = %d, %v", cost, err)
	}
	// CRLF dari terminal Windows tidak ikut jadi bagian sandi.
	if bcrypt.CompareHashAndPassword(hash, []byte("sandi-admin-panjang")) != nil {
		t.Error("hash tidak cocok dengan sandi tanpa akhir baris")
	}

	withStdin(t, "pendek\n")
	_, err = runCLI(t, "hash-password")
	wantErr(t, err, "minimal 10 karakter")

	withStdin(t, strings.Repeat("a", 73)+"\n")
	_, err = runCLI(t, "hash-password")
	wantErr(t, err, "maksimal 72 byte")
}

func TestCLI_EventShow(t *testing.T) {
	e := setupCLI(t)
	e.register(t, person("budi"))
	out, err := runCLI(t, "event", "show")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "No Void Minds Doomsday", "Avengers: Doomsday", "(kosong)",
		"terkonfirmasi 1 peserta (1 registrasi Regular, 0 VIP)", "batal 0 registrasi")
	for _, gone := range []string{"capacity", "daftar tunggu"} {
		if strings.Contains(out, gone) {
			t.Errorf("event show masih memuat %q:\n%s", gone, out)
		}
	}
}

func TestCLI_EventSet(t *testing.T) {
	e := setupCLI(t)
	ok := []struct {
		field, value, out, check string
	}{
		{"max_guests_vip", "2", "max_guests_vip: 3  ->  2", `SELECT count(*) FROM event_config WHERE max_guests_vip = 2`},
		// Jam dibaca sebagai WIB: 19.00 WIB sama dengan 12.00 UTC.
		{"show_at", "2026-12-16 19:00", "show_at: (kosong)  ->  2026-12-16 19:00 WIB", `SELECT count(*) FROM event_config WHERE show_at = '2026-12-16 12:00Z'`},
		{"gather_at", "2026-12-16 18:15", "->  2026-12-16 18:15 WIB", `SELECT count(*) FROM event_config WHERE gather_at = '2026-12-16 11:15Z'`},
		{"cinema_name", "CGV Grand Indonesia", "->  CGV Grand Indonesia", `SELECT count(*) FROM event_config WHERE cinema_name = 'CGV Grand Indonesia'`},
		{"cinema_name", "-", "->  (kosong)", `SELECT count(*) FROM event_config WHERE cinema_name IS NULL`},
		{"address", "  Jl. M.H. Thamrin No. 1, Menteng, Jakarta Pusat  ", "address: (kosong)  ->  Jl. M.H. Thamrin No. 1, Menteng, Jakarta Pusat", `SELECT count(*) FROM event_config WHERE address = 'Jl. M.H. Thamrin No. 1, Menteng, Jakarta Pusat'`},
		{"address", "-", "address: Jl. M.H. Thamrin No. 1, Menteng, Jakarta Pusat  ->  (kosong)", `SELECT count(*) FROM event_config WHERE address IS NULL`},
		{"map_url", "https://maps.app.goo.gl/cgv", "->  https://maps.app.goo.gl/cgv", `SELECT count(*) FROM event_config WHERE map_url = 'https://maps.app.goo.gl/cgv'`},
		{"map_url", "-", "->  (kosong)", `SELECT count(*) FROM event_config WHERE map_url IS NULL`},
		{"is_open", "false", "is_open: true  ->  false", `SELECT count(*) FROM event_config WHERE NOT is_open`},
		{"title", "  Nobar NVM  ", "->  Nobar NVM", `SELECT count(*) FROM event_config WHERE title = 'Nobar NVM'`},
	}
	for _, c := range ok {
		out, err := runCLI(t, "event", "set", c.field, c.value)
		if err != nil {
			t.Errorf("set %s %q: %v", c.field, c.value, err)
			continue
		}
		mustContain(t, out, c.out)
		if n := e.QueryInt(t, c.check); n != 1 {
			t.Errorf("set %s %q tidak tersimpan", c.field, c.value)
		}
	}

	bad := []struct{ field, value, msg string }{
		// Kapasitas sudah dihapus sejak migrasi 0009.
		{"capacity", "5", "tidak dikenal"},
		{"max_guests_vip", "4", "harus angka 1 sampai 3"},
		{"max_guests_vip", "0", "harus angka 1 sampai 3"},
		{"show_at", "16-12-2026 19:00", "YYYY-MM-DD HH:MM"},
		// Jam kumpul setelah jam tayang ditolak dengan pesan yang sama seperti di halaman admin.
		{"gather_at", "2026-12-16 20:00", "jam kumpul"},
		{"show_until", "2026-12-16 18:00", "Waktu selesai harus setelah waktu mulai"},
		{"map_url", "http://maps.app.goo.gl/cgv", "https://"},
		{"map_url", "maps.example", "https://"},
		{"map_url", "https://maps.example/cgv", "Google Maps"},
		{"cinema_name", strings.Repeat("a", 101), "Lokasi maksimal 100 karakter"},
		{"is_open", "mungkin", "is_open"},
		{"title", "-", "tidak boleh kosong"},
		{"film_title", "", "tidak boleh kosong"},
		{"lokasi", "x", "tidak dikenal"},
	}
	for _, c := range bad {
		_, err := runCLI(t, "event", "set", c.field, c.value)
		wantErr(t, err, c.msg)
	}
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE max_guests_vip = 2 AND title = 'Nobar NVM'`); n != 1 {
		t.Error("nilai yang ditolak tetap mengubah event_config")
	}
}

func TestCLI_Cancel(t *testing.T) {
	e := setupCLI(t)
	e.invite(t, "vipb", "vip")
	e.register(t, person("andi"))
	b := e.register(t, registration.AttendeeRequest{FullName: "Bayu", Email: "bayu@email.com", AccountName: "vipb"}, person("bella"))

	// Kode boleh diketik huruf kecil dan berspasi, seperti saat dibacakan peserta.
	out, err := runCLI(t, "cancel", "  "+strings.ToLower(b.Code)+" ")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, b.Code+" (2 orang)", "status confirmed cancelled", "peserta terkonfirmasi 3 1",
		"Nama akun undangannya bisa dipakai mendaftar lagi.")
	if strings.Contains(out, "tunggu") {
		t.Errorf("keluaran masih menyebut daftar tunggu:\n%s", out)
	}

	_, err = runCLI(t, "cancel", b.Code)
	wantErr(t, err, "sudah batal")
	_, err = runCLI(t, "cancel", "NVM-DD-ZZZZZZ")
	if !errors.Is(err, registration.ErrNotFound) {
		t.Errorf("kode tidak ada: %v", err)
	}
	_, err = runCLI(t, "cancel", "NVM-DD-0000")
	wantErr(t, err, "format kode tidak valid")
}

func TestCLI_Rename(t *testing.T) {
	e := setupCLI(t)
	a := e.register(t, person("budi"))
	e.register(t, person("sari"))

	out, err := runCLI(t, "rename", a.Code, "0", "--name", " Budi Baru ", "--account", " @budi_baru ")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "budi", "Budi Baru", "@budi_baru", "budi@email.com")
	if n := e.QueryInt(t, `SELECT count(*) FROM attendees WHERE full_name = 'Budi Baru' AND account_name = '@budi_baru' AND email = 'budi@email.com'`); n != 1 {
		t.Error("rename tidak tersimpan, atau email ikut berubah")
	}

	bad := []struct {
		args []string
		msg  string
	}{
		{[]string{a.Code, "0", "--email", "SARI@email.com"}, "sudah dipakai peserta aktif lain"},
		{[]string{a.Code, "0", "--email", "bukan-email"}, "Format email belum benar"},
		{[]string{a.Code, "0", "--name", ""}, "Nama lengkap wajib diisi."},
		{[]string{a.Code, "2", "--name", "X"}, "tidak punya peserta di posisi 2"},
		{[]string{a.Code, "4", "--name", "X"}, "posisi harus 0"},
		{[]string{a.Code, "nol", "--name", "X"}, "posisi harus angka"},
		{[]string{a.Code, "0", "--name", "Budi Baru"}, "tidak ada yang berubah"},
		{[]string{"NVM-DD-ZZZZZZ", "0", "--name", "X"}, "tidak ditemukan"},
	}
	for _, c := range bad {
		_, err := runCLI(t, append([]string{"rename"}, c.args...)...)
		wantErr(t, err, c.msg)
	}
	if _, err := runCLI(t, "rename", a.Code, "0", "--usia", "20"); !errors.Is(err, errUsage) {
		t.Errorf("flag tidak dikenal: %v", err)
	}
}

// Perintah lama vip tetap jalan sebagai alias invite --tier vip.
func TestCLI_VIPAlias(t *testing.T) {
	e := setupCLI(t)
	out, err := runCLI(t, "vip", "add", "Satu", "@dua", "@", "SATU")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Daftar VIP.", "ditambah: Satu, @dua", `ditolak: "@", Nama akun harus berisi huruf atau angka, bukan hanya simbol atau emoji.`)
	if n := e.QueryInt(t, `SELECT count(*) FROM invited_accounts WHERE tier = 'vip'`); n != 2 {
		t.Errorf("%d nama VIP, mau 2", n)
	}

	reg := e.register(t, registration.AttendeeRequest{FullName: "Dua", Email: "dua@email.com", AccountName: "dua"})
	if reg.Type != "vip" {
		t.Errorf("nama dari vip add terdaftar sebagai %s", reg.Type)
	}
	out, err = runCLI(t, "vip", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "@dua", reg.Code, "Satu", "2 nama, 2 aktif.")

	_, err = runCLI(t, "vip", "add", "--tier", "regular", "tiga")
	wantErr(t, err, "perintah vip selalu memakai daftar VIP")

	out, err = runCLI(t, "vip", "off", " @SATU ")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Satu (VIP) sekarang nonaktif.", "registrasinya tetap berlaku")
	out, _ = runCLI(t, "vip", "list")
	mustContain(t, out, "2 nama, 1 aktif.")

	out, err = runCLI(t, "vip", "on", "satu")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Satu (VIP) sekarang aktif.")

	out, err = runCLI(t, "vip", "add", "satu")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "sudah ada: Satu")

	_, err = runCLI(t, "vip", "off", "tidak-ada")
	wantErr(t, err, "tidak ada di daftar undangan")
}

func TestCLI_Invite(t *testing.T) {
	e := setupCLI(t)
	_, err := runCLI(t, "invite", "add", "budi")
	wantErr(t, err, "--tier regular atau --tier vip")
	_, err = runCLI(t, "invite", "add", "budi", "--tier", "solo")
	wantErr(t, err, "--tier harus regular atau vip")

	// --tier boleh ditulis sebelum atau sesudah nama.
	out, err := runCLI(t, "invite", "add", "--tier", "regular", "Reguler", "@dipakai")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Daftar Regular.", "ditambah: Reguler, @dipakai")
	out, err = runCLI(t, "invite", "add", "Vina", "--tier=vip")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Daftar VIP.", "ditambah: Vina")

	// Nama yang ada di daftar lain disebut daftarnya.
	out, err = runCLI(t, "invite", "add", "--tier", "vip", "reguler")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, `ditolak: "Reguler", Sudah ada di daftar Regular.`)

	reg := e.register(t, registration.AttendeeRequest{FullName: "Dipa", Email: "dipa@email.com", AccountName: "dipakai"})
	if reg.Type != "solo" {
		t.Errorf("nama Regular terdaftar sebagai %s", reg.Type)
	}
	out, err = runCLI(t, "invite", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Reguler Regular aktif -", "@dipakai Regular aktif "+reg.Code, "Vina VIP aktif -", "3 nama, 3 aktif.")
	out, _ = runCLI(t, "invite", "list", "--tier", "vip")
	mustContain(t, out, "Vina", "1 nama, 1 aktif.")

	// Pindah tier: nama bebas boleh, nama yang dipakai registrasi aktif ditolak dengan pesan jelas.
	out, err = runCLI(t, "invite", "move", "@REGULER", "--tier", "vip")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Reguler sekarang di daftar VIP.")
	_, err = runCLI(t, "invite", "move", "reguler", "--tier", "vip")
	wantErr(t, err, "sudah ada di daftar itu")
	_, err = runCLI(t, "invite", "move", "dipakai", "--tier", "vip")
	wantErr(t, err, "sedang dipakai registrasi aktif")
	if n := e.QueryInt(t, `SELECT count(*) FROM invited_accounts WHERE account_key = 'dipakai' AND tier = 'regular'`); n != 1 {
		t.Error("nama yang dipakai ikut pindah")
	}
	_, err = runCLI(t, "invite", "move", "tidak-ada", "--tier", "vip")
	wantErr(t, err, "tidak ada di daftar undangan")

	out, err = runCLI(t, "invite", "off", "vina")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Vina (VIP) sekarang nonaktif.")
}

func TestCLI_EventExchangeAt(t *testing.T) {
	e := setupCLI(t)
	if _, err := runCLI(t, "event", "set", "show_at", "2026-12-16 19:00"); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "event", "set", "exchange_at", "2026-12-16 17:00")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "exchange_at: (kosong) -> 2026-12-16 17:00 WIB")
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE exchange_at = '2026-12-16 10:00Z'`); n != 1 {
		t.Error("exchange_at tidak tersimpan dalam WIB")
	}
	out, _ = runCLI(t, "event", "show")
	mustContain(t, out, "exchange_at 2026-12-16 17:00 WIB")

	// Penukaran kartu setelah film mulai ditolak, pesannya sama dengan halaman admin.
	_, err = runCLI(t, "event", "set", "exchange_at", "2026-12-16 20:00")
	wantErr(t, err, "Ticket Exchange harus mulai sebelum")

	out, err = runCLI(t, "event", "set", "exchange_at", "-")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "-> (kosong)")
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE exchange_at IS NULL`); n != 1 {
		t.Error("exchange_at tidak dikosongkan")
	}
}

func TestCLI_RenameSize(t *testing.T) {
	e := setupCLI(t)
	e.invite(t, "vipku", "vip")
	res := e.register(t, registration.AttendeeRequest{FullName: "Vina", Email: "vina@email.com", AccountName: "vipku"}, person("tamu"))

	out, err := runCLI(t, "rename", res.Code, "0", "--size", "XXL")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "size M XXL")
	if strings.Contains(out, "alamat") {
		t.Errorf("rename masih menampilkan alamat:\n%s", out)
	}
	if n := e.QueryInt(t, `SELECT count(*) FROM attendees WHERE position = 0 AND size = 'XXL'`); n != 1 {
		t.Error("rename size tidak tersimpan")
	}

	bad := []struct {
		args []string
		msg  string
	}{
		{[]string{res.Code, "0", "--size", "XXXL"}, "Pilih size badan."},
		{[]string{res.Code, "1", "--size", "XXXL"}, "Pilih size badan."},
	}
	for _, c := range bad {
		_, err := runCLI(t, append([]string{"rename"}, c.args...)...)
		wantErr(t, err, c.msg)
	}
	// --address sudah dihapus, jadi dibaca sebagai flag tidak dikenal.
	if _, err := runCLI(t, "rename", res.Code, "0", "--address", "Jl. Mawar No. 1"); !errors.Is(err, errUsage) {
		t.Errorf("--address: %v", err)
	}
	if _, err := runCLI(t, "rename", res.Code, "1", "--name", "Tamu Baru"); err != nil {
		t.Errorf("rename tamu: %v", err)
	}
}

func TestCLI_EventExchangeUntil(t *testing.T) {
	e := setupCLI(t)

	// Akhir tanpa mulai ditolak.
	_, err := runCLI(t, "event", "set", "exchange_until", "2026-12-16 20:00")
	wantErr(t, err, "Isi jam mulai Ticket Exchange dulu")

	if _, err := runCLI(t, "event", "set", "exchange_at", "2026-12-16 19:00"); err != nil {
		t.Fatal(err)
	}
	// Akhir sama dengan atau sebelum mulai ditolak.
	for _, v := range []string{"2026-12-16 19:00", "2026-12-16 18:00"} {
		_, err = runCLI(t, "event", "set", "exchange_until", v)
		wantErr(t, err, "Ticket Exchange selesai harus setelah mulainya")
	}

	out, err := runCLI(t, "event", "set", "exchange_until", "2026-12-17 10:00")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "exchange_until: (kosong) -> 2026-12-17 10:00 WIB")
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE exchange_until = '2026-12-17 03:00Z'`); n != 1 {
		t.Error("exchange_until tidak tersimpan dalam WIB")
	}
	out, _ = runCLI(t, "event", "show")
	mustContain(t, out, "exchange_until 2026-12-17 10:00 WIB")

	// Mulai tidak bisa dikosongkan selama akhir masih terisi, dan pesannya menyebut urutannya.
	_, err = runCLI(t, "event", "set", "exchange_at", "-")
	wantErr(t, err, "kosongkan dulu dengan: event set exchange_until -")

	out, err = runCLI(t, "event", "set", "exchange_until", "-")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "exchange_until: 2026-12-17 10:00 WIB -> (kosong)")
	if _, err := runCLI(t, "event", "set", "exchange_at", "-"); err != nil {
		t.Errorf("mengosongkan exchange_at setelah exchange_until: %v", err)
	}
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE exchange_at IS NULL AND exchange_until IS NULL`); n != 1 {
		t.Error("jadwal tukar kartu tidak kosong")
	}
}

func TestCLI_EventShowUntil(t *testing.T) {
	e := setupCLI(t)

	// Akhir tanpa mulai ditolak.
	_, err := runCLI(t, "event", "set", "show_until", "2026-12-16 23:00")
	wantErr(t, err, "Isi waktu mulai acara dulu")

	if _, err := runCLI(t, "event", "set", "show_at", "2026-12-16 18:00"); err != nil {
		t.Fatal(err)
	}
	_, err = runCLI(t, "event", "set", "show_until", "2026-12-16 18:00")
	wantErr(t, err, "Waktu selesai harus setelah waktu mulai")

	out, err := runCLI(t, "event", "set", "show_until", "2026-12-16 23:00")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "show_until: (kosong) -> 2026-12-16 23:00 WIB")
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE show_until = '2026-12-16 16:00Z'`); n != 1 {
		t.Error("show_until tidak tersimpan dalam WIB")
	}
	out, _ = runCLI(t, "event", "show")
	mustContain(t, out, "show_until 2026-12-16 23:00 WIB")

	// show_at tidak bisa dikosongkan selama show_until terisi, dan pesannya menyebut urutannya.
	_, err = runCLI(t, "event", "set", "show_at", "-")
	wantErr(t, err, "kosongkan dulu dengan: event set show_until -")

	out, err = runCLI(t, "event", "set", "show_until", "-")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "show_until: 2026-12-16 23:00 WIB -> (kosong)")
	if _, err := runCLI(t, "event", "set", "show_at", "-"); err != nil {
		t.Errorf("mengosongkan show_at setelah show_until: %v", err)
	}
}

func TestCLI_Batch(t *testing.T) {
	e := setupCLI(t)
	out, err := runCLI(t, "batch", "add", "  Gelombang 2  ")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Batch Gelombang 2 dibuat, belum ada jadwal.")
	_, err = runCLI(t, "batch", "add", "gelombang 2")
	wantErr(t, err, "Nama batch sudah dipakai.")

	// Jam dibaca sebagai WIB dan berlaku per menit.
	out, err = runCLI(t, "batch", "set", "GELOMBANG 2", "opens_at", "2099-12-10 09:00")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "buka 2099-12-10 09:00 WIB, tutup (kosong)")
	if _, err := runCLI(t, "batch", "set", "Gelombang 2", "closes_at", "2099-12-14 23:59"); err != nil {
		t.Fatal(err)
	}
	if n := e.QueryInt(t, `SELECT count(*) FROM invite_batches WHERE name = 'Gelombang 2'
		AND opens_at = '2099-12-10 02:00Z' AND closes_at = '2099-12-14 16:59Z'`); n != 1 {
		t.Error("jadwal batch tidak tersimpan dalam WIB")
	}
	_, err = runCLI(t, "batch", "set", "Gelombang 2", "closes_at", "2099-12-01 00:00")
	wantErr(t, err, "Jam buka harus sebelum jam tutup.")
	_, err = runCLI(t, "batch", "set", "Gelombang 2", "closes_at", "14-12-2099")
	wantErr(t, err, "YYYY-MM-DD HH:MM")
	_, err = runCLI(t, "batch", "set", "Gelombang 2", "warna", "x")
	wantErr(t, err, "field batch hanya name, opens_at, atau closes_at")
	_, err = runCLI(t, "batch", "set", "Tidak Ada", "name", "x")
	wantErr(t, err, "tidak ditemukan")

	// Registrasi dicatat di batch yang sedang buka (Batch uji), bukan di batch lain.
	e.invite(t, "rani", "regular")
	reg := e.register(t, person("rani"))
	if n := e.QueryInt(t, `SELECT count(*) FROM registrations r JOIN invite_batches b ON b.id = r.batch_id
		WHERE r.code = $1 AND b.name = $2`, reg.Code, testBatch); n != 1 {
		t.Error("registrasi tidak tercatat di batch uji")
	}
	out, err = runCLI(t, "batch", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Batch uji", "terbuka", "Gelombang 2 2099-12-10 09:00 WIB 2099-12-14 23:59 WIB belum buka 0",
		"23:59 berarti sampai 23:59:59 WIB")
	// Link batch ikut tampil, dengan kode yang sama dengan database.
	_, link, found := strings.Cut(out[strings.Index(out, "Gelombang 2"):], "https://letter.novoidminds.com/?b=")
	if !found || len(link) < 8 ||
		e.QueryInt(t, `SELECT count(*) FROM invite_batches WHERE name = 'Gelombang 2' AND link_code = $1`, link[:8]) != 1 {
		t.Errorf("link Gelombang 2 tidak tampil atau kodenya salah:\n%s", out)
	}

	out, err = runCLI(t, "batch", "set", "Gelombang 2", "name", "Gelombang Dua")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Batch Gelombang Dua:")
	if _, err := runCLI(t, "batch", "set", "Gelombang Dua", "opens_at", "-"); err != nil {
		t.Errorf("kosongkan jadwal: %v", err)
	}
}

// event set --note mengubah dan mengosongkan catatan acara, rundown list menampilkan seed migrasi 0018.
func TestCLI_EventNoteDanRundown(t *testing.T) {
	e := setupCLI(t)
	out, err := runCLI(t, "event", "set", "--note", "  Goodie bag untuk 50 orang pertama ")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "event_note: Free food & beverage for the first 100 people -> Goodie bag untuk 50 orang pertama")
	out, err = runCLI(t, "event", "show")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "event_note Goodie bag untuk 50 orang pertama")
	if _, err := runCLI(t, "event", "set", "--note", ""); err != nil {
		t.Fatal(err)
	}
	if n := e.QueryInt(t, `SELECT count(*) FROM event_config WHERE event_note IS NULL`); n != 1 {
		t.Error("catatan tidak dikosongkan")
	}
	if _, err := runCLI(t, "event", "set", "--note", strings.Repeat("a", 161)); err == nil || !strings.Contains(err.Error(), "maksimal 160 karakter") {
		t.Errorf("161 karakter = %v", err)
	}

	out, err = runCLI(t, "rundown", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out,
		"1 15.00 - 18.00 WIB Ticket exchange and get the special package Doomsday Collection",
		"2 16.00 WIB Enjoy the Fashion Showcase",
		"3 18.00 WIB Witness Avengers: Doomsday ya")
}
