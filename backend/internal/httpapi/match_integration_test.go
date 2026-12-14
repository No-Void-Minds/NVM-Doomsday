//go:build integration

package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Pasangan dari testdata/kunci-longgar.json: nama di daftar, nama yang diketik pendaftar.
func loosePairs(t *testing.T) []struct {
	Daftar  string `json:"daftar"`
	Ketik   string `json:"ketik"`
	Longgar string `json:"longgar"`
	Cocok   bool   `json:"cocok"`
} {
	t.Helper()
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
	return file.Pasangan
}

// Lapis kedua: nama yang hanya beda titik, garis bawah, atau spasi tetap cocok lewat kunci longgar, dan kolom
// generated loose_key di database sama dengan LooseKey di Go.
func TestCocok_KunciLonggar(t *testing.T) {
	a := newAPI(t)
	a.login()
	for _, c := range loosePairs(t) {
		a.env.Exec(t, `TRUNCATE invited_accounts CASCADE`)
		a.invite("vip", c.Daftar)
		key := registration.NormalizeAccount(c.Daftar)
		if registration.LooseKey(key) != c.Longgar ||
			a.env.QueryInt(t, `SELECT count(*) FROM invited_accounts WHERE account_key = $1 AND loose_key = $2`, key, c.Longgar) != 1 {
			t.Errorf("%q: loose_key database atau Go bukan %q", c.Daftar, c.Longgar)
		}
		// Tidak cocok bukan error lagi: pendaftar diperlakukan sebagai Regular.
		want := map[bool]string{true: "vip", false: "regular"}[c.Cocok]
		if w := a.check(c.Ketik); w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != want {
			t.Errorf("%q vs %q: account-check = %d %s, mau %s", c.Daftar, c.Ketik, w.Code, w.Body, want)
		}
	}
}

// Kunci longgar sama untuk dua nama VIP aktif: tulisan tanpa titik atau garis bawah tidak memblokir, tapi
// dianggap Regular tanpa menyebut nama-nama itu. Tulisan persis tetap VIP. Pendaftaran memakai aturan yang sama.
func TestCocok_AmbiguJadiRegular(t *testing.T) {
	a := newAPI(t)
	a.invite("vip", "fredi.praseptio", "fredi_praseptio")

	w := a.check("fredipraseptio")
	if body := w.Body.String(); w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != "regular" ||
		strings.Contains(body, "fredi.praseptio") || strings.Contains(body, "fredi_praseptio") {
		t.Errorf("cek ambigu = %d %s", w.Code, body)
	}
	code := a.registerCode(p("fredi", "fredi praseptio"))
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE code = $1 AND type = 'solo' AND invited_account_id IS NULL`, code); n != 1 {
		t.Errorf("registrasi ambigu bukan Regular tanpa tautan")
	}

	for _, typed := range []string{"fredi.praseptio", "@Fredi_Praseptio"} {
		if w := a.check(typed); w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != "vip" {
			t.Errorf("%q: account-check = %d %s", typed, w.Code, w.Body)
		}
	}
	code = a.registerCode(p("fredo", "fredi.praseptio"), p("tamu", "tamu"))
	if n := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE code = $1 AND type = 'vip'`, code); n != 1 {
		t.Errorf("tulisan persis bukan VIP")
	}
}

// Kunci persis yang nonaktif berhenti di situ, tidak jatuh ke akun lain yang mirip. Kunci longgar hanya melihat
// nama aktif, jadi kalau yang mirip nonaktif, satu-satunya nama aktif tetap cocok.
func TestCocok_NonaktifTidakJatuhKeLonggar(t *testing.T) {
	a := newAPI(t)
	a.invite("vip", "kiki.rr", "kiki_rr")
	a.login()
	if w := a.patchInvite(a.inviteList().find("kiki.rr").ID, map[string]bool{"is_active": false}); w.Code != http.StatusNoContent {
		t.Fatalf("nonaktifkan = %d %s", w.Code, w.Body)
	}
	a.cookie = nil
	for typed, want := range map[string]string{"kiki.rr": "regular", "kikirr": "vip"} {
		if w := a.check(typed); w.Code != http.StatusOK || decode[map[string]any](t, w)["tier"] != want {
			t.Errorf("%s = %d %s, mau %s", typed, w.Code, w.Body, want)
		}
	}
}

// Daftar "Iben M.D.", pendaftar menulis "iben md": terdaftar sebagai VIP lewat kunci longgar.
func TestCocok_DaftarLonggar(t *testing.T) {
	a := newAPI(t)
	a.invite("vip", "Iben M.D.")
	code := a.registerCode(p("iben", "iben md"))
	if got := a.env.QueryInt(t, `SELECT count(*) FROM registrations r JOIN invited_accounts i ON i.id = r.invited_account_id
		WHERE r.code = $1 AND i.account_name = 'Iben M.D.' AND r.type = 'vip'`, code); got != 1 {
		t.Errorf("registrasi %s tidak terhubung ke nama Iben M.D. sebagai VIP", code)
	}
}

// Admin tetap boleh menambah nama yang kunci longgarnya sama dengan nama lain, tapi laporan memberi peringatan
// berisi nama yang mirip. Kunci persis yang sama tetap ditolak.
func TestAdminInvites_PeringatanMirip(t *testing.T) {
	a := newAPI(t)
	a.login()
	a.invite("regular", "fredi.praseptio")
	rep := a.invite("vip", "fredi_praseptio", "budi", "@fredi.praseptio")
	if strings.Join(rep.Added, ",") != "fredi_praseptio,budi" {
		t.Errorf("ditambah = %v", rep.Added)
	}
	if len(rep.Similar) != 1 || rep.Similar[0].AccountName != "fredi_praseptio" ||
		strings.Join(rep.Similar[0].SimilarTo, ",") != "fredi.praseptio" {
		t.Errorf("peringatan mirip = %+v", rep.Similar)
	}
	// "@fredi.praseptio" kunci persisnya sama dengan nama di daftar Regular, jadi ditolak, bukan diperingatkan.
	if len(rep.Rejected) != 1 || rep.Rejected[0].AccountName != "@fredi.praseptio" ||
		!strings.Contains(rep.Rejected[0].Message, "kunci pencocokannya sama") {
		t.Errorf("ditolak = %+v", rep.Rejected)
	}
	// Nama ketiga yang mirip menyebut kedua nama sebelumnya.
	rep = a.invite("regular", "fredi__praseptio")
	if len(rep.Similar) != 1 || strings.Join(rep.Similar[0].SimilarTo, ",") != "fredi.praseptio,fredi_praseptio" {
		t.Errorf("peringatan mirip kedua = %+v", rep.Similar)
	}
}
