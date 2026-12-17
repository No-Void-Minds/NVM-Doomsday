package catalog

import (
	"os"
	"strings"
	"testing"
)

func TestValidLinkURL(t *testing.T) {
	ok := []string{
		"",
		"https://shopee.co.id/nvm-doom-i.1.2",
		"https://s.shopee.co.id/abc",
		"https://id.shp.ee/xyz",
		"https://SHOPEE.co.id/x",
		"https://shop.tiktok.com/view/product/1",
		"https://www.tiktok.com/@nvm/product/1",
		"https://vt.tiktok.com/ZSabc/",
		"https://vm.tiktok.com/ZMabc/",
	}
	bad := []string{
		"http://shopee.co.id/x",
		"https://shopee.co.id.evil.com/x",
		"https://evil.com/shopee.co.id",
		"https://user@shopee.co.id/x",
		"https://shopee.co.id:8443/x",
		"javascript:alert(1)",
		"//shopee.co.id/x",
		"https://shopee.com/x",
		"https:shopee.co.id",
		"http://shop.tiktok.com/x",
		"https://tiktok.com/x",
		"https://shop.tiktok.com.evil.com/x",
		"https://tiktok-shop.com/x",
	}
	for _, u := range ok {
		if !ValidLinkURL(u) {
			t.Errorf("%q ditolak", u)
		}
	}
	for _, u := range bad {
		if ValidLinkURL(u) {
			t.Errorf("%q diterima", u)
		}
	}
}

const valid = `{
  "products": [
    {"slug": "doom", "name": "DOOM", "variant": "Charcoal - OVZ", "image": "/products/retail-v2-doom-front.webp", "shopee_url": ""},
    {"slug": "mask", "name": "MASK", "variant": "", "image": "/products/retail-v2-mask-front.webp", "shopee_url": "https://shopee.co.id/a"}
  ]
}`

func TestParse_Valid(t *testing.T) {
	c, err := Parse([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Products) != 2 || c.Rundown == nil || len(c.Rundown) != 0 {
		t.Errorf("katalog = %+v", c)
	}
	if p, ok := c.Find("mask"); !ok || p.ShopeeURL != "https://shopee.co.id/a" {
		t.Errorf("Find = %+v %v", p, ok)
	}
	if _, ok := c.Find("tidak-ada"); ok {
		t.Error("slug tak dikenal ditemukan")
	}
}

func TestParse_KesalahanDenganBaris(t *testing.T) {
	cases := []struct{ name, from, to, want string }{
		{"slug besar", `"slug": "doom"`, `"slug": "Doom"`, `baris 3: slug "Doom"`},
		{"field limited lama", `"variant": "Charcoal - OVZ"`, `"variant": "", "category": "limited"`, `unknown field "category"`},
		{"gambar", `"/products/retail-v2-doom-front.webp"`, `"/img/x.gif"`, `baris 3: image "/img/x.gif"`},
		{"link bukan shopee", `"https://shopee.co.id/a"`, `"https://evil.com/a"`, `baris 4: shopee_url "https://evil.com/a"`},
		{"slug ganda", `"slug": "mask"`, `"slug": "doom"`, `baris 4: slug "doom" sudah dipakai produk ke-1`},
		{"gambar belakang", `"variant": "Charcoal - OVZ",`, `"variant": "Charcoal - OVZ", "image_back": "/img/back.gif",`, `baris 3: image_back "/img/back.gif"`},
		{"nama kosong", `"name": "DOOM"`, `"name": " "`, "baris 3: name wajib diisi"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(strings.Replace(valid, tc.from, tc.to, 1)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, mau mengandung %q", err, tc.want)
			}
		})
	}
}

func TestParse_EkstensiGambar(t *testing.T) {
	for _, img := range []string{"/products/retail-v2-doom-front.webp", "/products/retail-v2-doom-front.jpg", "/products/retail-v2-doom-front.png"} {
		if _, err := Parse([]byte(strings.Replace(valid, "/products/retail-v2-doom-front.webp", img, 1))); err != nil {
			t.Errorf("%s ditolak: %v", img, err)
		}
	}
	for _, img := range []string{"/products/retail-v2-doom-front.WEBP", "/products/retail-v2-doom-front.webp.exe", "/products/retail-v2-doom-front.gif", "/products/../x.webp", "products/retail-v2-doom-front.webp"} {
		if _, err := Parse([]byte(strings.Replace(valid, "/products/retail-v2-doom-front.webp", img, 1))); err == nil {
			t.Errorf("%s diterima", img)
		}
	}
}

func TestParse_JSONRusak(t *testing.T) {
	cases := map[string]string{
		"koma hilang":       strings.Replace(valid, `"image": "/products/retail-v2-doom-front.webp",`, `"image": "/products/retail-v2-doom-front.webp"`, 1),
		"field salah ketik": strings.Replace(valid, `"shopee_url": ""`, `"shope_url": ""`, 1),
		"tipe salah":        strings.Replace(valid, `"name": "DOOM"`, `"name": 1`, 1),
		"kosong":            `{"products": []}`,
		"rundown kurang":    strings.Replace(valid, "\n  ]\n}", "\n  ],\n  \"rundown\": [{\"time\": \"19.00\"}]\n}", 1),
		"isi tambahan":      valid + "{}",
	}
	for name, data := range cases {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s: diterima", name)
		}
	}
	_, err := Parse([]byte(cases["koma hilang"]))
	if err == nil || !strings.Contains(err.Error(), "baris 3") {
		t.Errorf("JSON rusak tanpa baris: %v", err)
	}
}

// File yang benar-benar dipakai di server juga harus lolos.
func TestLoad_FileData(t *testing.T) {
	c, err := Load("../../data/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	// 21 produk retail, sesuai katalog Desember 2026. Limited sudah dihapus.
	for _, p := range c.Products {
		if _, err := os.Stat("../../../frontend/public" + p.Image); err != nil {
			t.Errorf("gambar %s tidak ada", p.Image)
		}
		if p.ImageBack != "" {
			if _, err := os.Stat("../../../frontend/public" + p.ImageBack); err != nil {
				t.Errorf("gambar belakang %s tidak ada", p.ImageBack)
			}
		}
	}
	// Rundown sama dengan letter: hanya acara utama yang disorot.
	var highlighted []string
	for _, r := range c.Rundown {
		if r.Highlight {
			highlighted = append(highlighted, r.Title)
		}
	}
	if len(c.Rundown) != 3 || len(highlighted) != 1 || highlighted[0] != "Witness Avengers: Doomsday" {
		t.Errorf("rundown = %+v", c.Rundown)
	}
	if len(c.Products) != 21 {
		t.Errorf("jumlah produk = %d, mau 21", len(c.Products))
	}
	if _, err := Load("tidak-ada.json"); err == nil {
		t.Error("file hilang diterima")
	}
}

// highlight opsional, paling banyak satu baris rundown.
func TestParse_RundownHighlight(t *testing.T) {
	rundown := func(rows string) string {
		return strings.Replace(valid, "\n  ]\n}", "\n  ],\n  \"rundown\": ["+rows+"]\n}", 1)
	}
	c, err := Parse([]byte(rundown(`{"time": "19.00", "title": "A"}, {"time": "20.00", "title": "B", "highlight": true}`)))
	if err != nil {
		t.Fatal(err)
	}
	if c.Rundown[0].Highlight || !c.Rundown[1].Highlight {
		t.Errorf("highlight = %+v", c.Rundown)
	}
	_, err = Parse([]byte(rundown(`{"time": "19.00", "title": "A", "highlight": true}, {"time": "20.00", "title": "B", "highlight": true}`)))
	if err == nil || !strings.Contains(err.Error(), "highlight hanya boleh satu baris, sudah dipakai rundown ke-1") {
		t.Errorf("dua highlight: %v", err)
	}
}

// platform opsional: kosong diisi dari host, diisi harus cocok dengan host, nilai lain ditolak.
func TestParse_Platform(t *testing.T) {
	item := func(url, platform string) string {
		return `{"products": [{"slug": "doom", "name": "DOOM", "variant": "", "image": "/products/retail-v2-doom-front.webp", "shopee_url": "` + url + `", "platform": "` + platform + `"}]}`
	}
	c, err := Parse([]byte(item("https://vt.tiktok.com/ZSabc/", "")))
	if err != nil || c.Products[0].Platform != PlatformTikTok {
		t.Errorf("platform dari host = %+v %v", c.Products, err)
	}
	if _, err := Parse([]byte(item("https://shop.tiktok.com/view/product/1", "tiktok"))); err != nil {
		t.Errorf("tiktok cocok ditolak: %v", err)
	}
	if _, err := Parse([]byte(item("", "tiktok"))); err != nil {
		t.Errorf("platform tanpa link ditolak: %v", err)
	}
	for _, bad := range [][3]string{
		{"https://shopee.co.id/a", "tiktok", "tidak cocok dengan host"},
		{"https://shop.tiktok.com/a", "lazada", "harus shopee atau tiktok"},
		{"https://tokopedia.com/a", "", "harus kosong atau https"},
	} {
		if _, err := Parse([]byte(item(bad[0], bad[1]))); err == nil || !strings.Contains(err.Error(), bad[2]) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}
