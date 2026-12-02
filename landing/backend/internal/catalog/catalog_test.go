package catalog

import (
	"os"
	"strings"
	"testing"
)

func TestValidShopeeURL(t *testing.T) {
	ok := []string{
		"",
		"https://shopee.co.id/nvm-doom-i.1.2",
		"https://s.shopee.co.id/abc",
		"https://id.shp.ee/xyz",
		"https://SHOPEE.co.id/x",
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
	}
	for _, u := range ok {
		if !ValidShopeeURL(u) {
			t.Errorf("%q ditolak", u)
		}
	}
	for _, u := range bad {
		if ValidShopeeURL(u) {
			t.Errorf("%q diterima", u)
		}
	}
}

const valid = `{
  "products": [
    {"slug": "doom", "category": "retail", "label": "", "name": "DOOM", "variant": "Charcoal - OVZ", "image": "/products/retail-doom.webp", "shopee_url": ""},
    {"slug": "cut-off-tshirt", "category": "limited", "label": "LIMITED", "name": "Cut Off T-Shirt", "variant": "", "image": "/products/limited-cut-off-tshirt.webp", "shopee_url": "https://shopee.co.id/a"}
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
	if p, ok := c.Find("cut-off-tshirt"); !ok || p.ShopeeURL != "https://shopee.co.id/a" {
		t.Errorf("Find = %+v %v", p, ok)
	}
	if _, ok := c.Find("tidak-ada"); ok {
		t.Error("slug tak dikenal ditemukan")
	}
}

func TestParse_KesalahanDenganBaris(t *testing.T) {
	cases := []struct{ name, from, to, want string }{
		{"slug besar", `"slug": "doom"`, `"slug": "Doom"`, `baris 3: slug "Doom"`},
		{"kategori", `"category": "retail"`, `"category": "promo"`, `baris 3: category "promo"`},
		{"gambar", `"/products/retail-doom.webp"`, `"/img/x.gif"`, `baris 3: image "/img/x.gif"`},
		{"link bukan shopee", `"https://shopee.co.id/a"`, `"https://evil.com/a"`, `baris 4: shopee_url "https://evil.com/a"`},
		{"slug ganda", `"slug": "cut-off-tshirt"`, `"slug": "doom"`, `baris 4: slug "doom" sudah dipakai produk ke-1`},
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
	for _, img := range []string{"/products/retail-doom.webp", "/products/retail-doom.jpg", "/products/retail-doom.png"} {
		if _, err := Parse([]byte(strings.Replace(valid, "/products/retail-doom.webp", img, 1))); err != nil {
			t.Errorf("%s ditolak: %v", img, err)
		}
	}
	for _, img := range []string{"/products/retail-doom.WEBP", "/products/retail-doom.webp.exe", "/products/retail-doom.gif", "/products/../x.webp", "products/retail-doom.webp"} {
		if _, err := Parse([]byte(strings.Replace(valid, "/products/retail-doom.webp", img, 1))); err == nil {
			t.Errorf("%s diterima", img)
		}
	}
}

func TestParse_JSONRusak(t *testing.T) {
	cases := map[string]string{
		"koma hilang":       strings.Replace(valid, `"image": "/products/retail-doom.webp",`, `"image": "/products/retail-doom.webp"`, 1),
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
	for _, p := range c.Products {
		if _, err := os.Stat("../../../frontend/public" + p.Image); err != nil {
			t.Errorf("gambar %s tidak ada", p.Image)
		}
	}
	if _, err := Load("tidak-ada.json"); err == nil {
		t.Error("file hilang diterima")
	}
}
