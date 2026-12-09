package registration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// File yang sama dibaca Vitest untuk normalizeAccount, supaya cocok tidaknya nama VIP sama di kedua sisi.
func TestNormalizeAccount_KasusBersama(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normalisasi-nama-akun.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Kasus []struct {
			Input string `json:"input"`
			Hasil string `json:"hasil"`
		} `json:"kasus"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Kasus) == 0 {
		t.Fatal("file kasus kosong")
	}
	for _, c := range file.Kasus {
		if got := NormalizeAccount(c.Input); got != c.Hasil {
			t.Errorf("NormalizeAccount(%+q) = %+q, mau %+q", c.Input, got, c.Hasil)
		}
	}
}

// Setiap nama yang lolos ValidateAccount disimpan sebagai account_key. CHECK migrasi 0016 hanya menerima kunci
// huruf kecil tanpa spasi dan simbol selain titik dan garis bawah, jadi kunci yang melanggarnya membuat tambah nama
// undangan gagal di database.
func TestNormalizeAccount_KunciMemenuhiCheckDatabase(t *testing.T) {
	inputs := []string{"budi", " @Budi ", "@ @ budi", "budi@toko", "NVM  Pixar", "AREZ_store°", "Toko 99 🔥", "fredi.praseptio", "frandeh_"}
	for _, in := range inputs {
		name, errs := ValidateAccount(in)
		if len(errs) > 0 {
			t.Errorf("%q: %v", in, errs)
			continue
		}
		key := NormalizeAccount(name)
		switch {
		case key == "":
			t.Errorf("%q: kunci kosong padahal lolos validasi", in)
		case strings.ContainsFunc(key, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '.' && r != '_'
		}):
			t.Errorf("%q: kunci %q berisi selain huruf, angka, titik, dan garis bawah", in, key)
		case key != strings.ToLower(key):
			t.Errorf("%q: kunci %q belum huruf kecil", in, key)
		}
		// Tidak idempoten berarti nama yang sama bisa menghasilkan kunci berbeda saat dicek ulang.
		if again := NormalizeAccount(key); again != key {
			t.Errorf("%q: tidak idempoten, %q lalu %q", in, key, again)
		}
	}
}

func TestValidateAccount(t *testing.T) {
	cases := []struct {
		in, wantName, wantMsg string
	}{
		{" budi ", "budi", ""},
		{" @Budi ", "@Budi", ""},
		// Nama tampilan disimpan seperti diketik tim: huruf besar dan spasi di tengah tidak diubah.
		{" NVM  Pixar ", "NVM  Pixar", ""},
		{"", "", "Nama akun wajib diisi."},
		{"   ", "", "Nama akun wajib diisi."},
		{"@", "@", MsgAccountNoKey},
		{"@@", "@@", MsgAccountNoKey},
		// Simbol atau emoji saja tidak punya kunci.
		{"🔥 ✨ °", "🔥 ✨ °", MsgAccountNoKey},
		{strings.Repeat("a", 50), strings.Repeat("a", 50), ""},
		{strings.Repeat("a", 51), strings.Repeat("a", 51), "Nama akun maksimal 50 karakter."},
		{"bu\u0007di", "bu\u0007di", "Nama akun berisi karakter yang tidak valid."},
	}
	for _, c := range cases {
		name, errs := ValidateAccount(c.in)
		if c.wantMsg == "" {
			if len(errs) > 0 {
				t.Errorf("%q: error tidak diharapkan %v", c.in, errs)
			}
			if name != c.wantName {
				t.Errorf("%q: nama = %q, mau %q", c.in, name, c.wantName)
			}
			continue
		}
		if len(errs) != 1 || errs[0].Field != "account_name" || errs[0].Message != c.wantMsg {
			t.Errorf("%q: errs = %+v, mau %q", c.in, errs, c.wantMsg)
		}
	}
}

// Link profil diambil @username-nya, jadi link panjang tetap lolos batas 50 karakter dan kuncinya sama.
func TestCleanAccount_LinkProfil(t *testing.T) {
	link := "https://www.tiktok.com/@novoidmindspixar?is_from_webapp=1&sender_device=pc&lang=id"
	if len(link) <= 50 {
		t.Fatal("link uji harus lebih dari 50 karakter")
	}
	name, errs := ValidateAccount(link)
	if len(errs) > 0 || name != "@novoidmindspixar" {
		t.Errorf("ValidateAccount(link) = %q %v", name, errs)
	}
	for _, in := range []string{"@novoidmindspixar", "novoidmindspixar", "https://www.tiktok.com/@novoidmindspixar?lang=id"} {
		if got := NormalizeAccount(in); got != "novoidmindspixar" {
			t.Errorf("NormalizeAccount(%q) = %q", in, got)
		}
	}
	// Nama profil biasa tidak diubah, termasuk huruf hias.
	if got := CleanAccount("  𝘼𝙍𝙀𝙕 𝙨𝙩𝙤𝙧𝙚° "); got != "𝘼𝙍𝙀𝙕 𝙨𝙩𝙤𝙧𝙚°" {
		t.Errorf("CleanAccount nama profil = %q", got)
	}
}

// File yang sama dibaca Vitest untuk looseAccount. Rumus SQL migrasi 0017 diuji di integration test.
func TestLooseKey_KasusBersama(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "kunci-longgar.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Pasangan []struct {
			Daftar  string `json:"daftar"`
			Ketik   string `json:"ketik"`
			Longgar string `json:"longgar"`
			Cocok   bool   `json:"cocok"`
		} `json:"pasangan"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Pasangan) == 0 {
		t.Fatal("file kasus kosong")
	}
	for _, c := range file.Pasangan {
		listed, typed := NormalizeAccount(c.Daftar), NormalizeAccount(c.Ketik)
		// Semua pasangan menguji lapis kedua: kunci persisnya harus berbeda.
		if listed == typed {
			t.Errorf("%q dan %q sudah sama di kunci persis %q", c.Daftar, c.Ketik, listed)
		}
		if got := LooseKey(listed); got != c.Longgar {
			t.Errorf("LooseKey(%q) = %q, mau %q", listed, got, c.Longgar)
		}
		if got := LooseKey(listed) == LooseKey(typed); got != c.Cocok {
			t.Errorf("%q vs %q: cocok = %v, mau %v", c.Daftar, c.Ketik, got, c.Cocok)
		}
	}
	// Nama dengan titik dan garis bawah saja punya kunci persis, tapi kunci longgarnya kosong dan tidak dipakai.
	if got := LooseKey(NormalizeAccount("°_.")); got != "" {
		t.Errorf("kunci longgar %q, mau kosong", got)
	}
}
