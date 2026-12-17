// Package catalog membaca dan memvalidasi data/catalog.json. File diisi tangan, jadi setiap kesalahan
// disebut lengkap dengan nomor barisnya supaya mudah diperbaiki sebelum server bisa jalan.
package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
)

type Product struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	// Baris kedua di kartu retail, misalnya "Charcoal - OVZ".
	Variant string `json:"variant"`
	Image   string `json:"image"`
	// Opsional: sisi belakang kaos. Kosong berarti kartu hanya punya sisi depan.
	ImageBack string `json:"image_back,omitempty"`
	// Kosong berarti belum ada link. Tidak pernah dikirim ke browser; browser hanya melihat /go/{slug}.
	// Nama field tetap shopee_url supaya katalog lama tetap terbaca, walau isinya boleh link TikTok Shop.
	ShopeeURL string `json:"shopee_url"`
	// shopee atau tiktok. Opsional: kalau kosong diisi dari host link, kalau diisi harus cocok dengan host.
	Platform string `json:"platform,omitempty"`
}

type RundownItem struct {
	Time  string `json:"time"`
	Title string `json:"title"`
	// Opsional: baris yang disorot hijau. Paling banyak satu baris.
	Highlight bool `json:"highlight,omitempty"`
}

type Catalog struct {
	Products []Product     `json:"products"`
	Rundown  []RundownItem `json:"rundown"`
}

const (
	PlatformShopee = "shopee"
	PlatformTikTok = "tiktok"
)

// Hanya domain Shopee dan TikTok Shop resmi, supaya /go tidak bisa dipakai sebagai pengalih ke situs lain.
// Nilainya platform pemilik host.
var allowedHosts = map[string]string{
	"shopee.co.id":    PlatformShopee,
	"s.shopee.co.id":  PlatformShopee,
	"id.shp.ee":       PlatformShopee,
	"shop.tiktok.com": PlatformTikTok,
	"www.tiktok.com":  PlatformTikTok,
	"vt.tiktok.com":   PlatformTikTok,
	"vm.tiktok.com":   PlatformTikTok,
}

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	imagePattern = regexp.MustCompile(`^/products/[a-z0-9]+(-[a-z0-9]+)*\.(jpg|png|webp)$`)
)

// ValidLinkURL: kosong (belum ada link) atau https ke host Shopee atau TikTok Shop yang diizinkan.
func ValidLinkURL(raw string) bool {
	_, ok := LinkPlatform(raw)
	return ok
}

// LinkPlatform: platform pemilik host link, "" untuk link kosong. ok false kalau link tidak diizinkan.
func LinkPlatform(raw string) (platform string, ok bool) {
	if raw == "" {
		return "", true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" {
		return "", false
	}
	// Port tidak diizinkan sama sekali, karena link toko asli tidak pernah memakainya.
	if u.Port() != "" {
		return "", false
	}
	platform, ok = allowedHosts[strings.ToLower(u.Hostname())]
	return platform, ok
}

// Load membaca file katalog dan menolak isi yang tidak valid.
func Load(path string) (Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, fmt.Errorf("baca katalog: %w", err)
	}
	return Parse(data)
}

// Parse dipisah dari Load supaya validasi bisa diuji tanpa file.
func Parse(data []byte) (Catalog, error) {
	var c Catalog
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Catalog{}, describeJSONError(data, err)
	}
	if dec.More() {
		return Catalog{}, errors.New("katalog: ada isi lain setelah objek JSON utama")
	}

	productLines := elementLines(data, "products")
	rundownLines := elementLines(data, "rundown")
	var problems []string
	add := func(lines []int, i int, format string, args ...any) {
		where := ""
		if i < len(lines) {
			where = fmt.Sprintf("baris %d: ", lines[i])
		}
		problems = append(problems, where+fmt.Sprintf(format, args...))
	}

	if len(c.Products) == 0 {
		problems = append(problems, "products kosong")
	}
	seen := make(map[string]int, len(c.Products))
	for i := range c.Products {
		p := &c.Products[i]
		switch {
		case !slugPattern.MatchString(p.Slug):
			add(productLines, i, "slug %q harus kebab-case huruf kecil, contoh cut-off-t-shirt", p.Slug)
		case seen[p.Slug] > 0:
			add(productLines, i, "slug %q sudah dipakai produk ke-%d", p.Slug, seen[p.Slug])
		default:
			seen[p.Slug] = i + 1
		}
		if strings.TrimSpace(p.Name) == "" {
			add(productLines, i, "name wajib diisi")
		}
		if !imagePattern.MatchString(p.Image) {
			add(productLines, i, "image %q harus berawalan /products/ dan berakhiran .jpg, .png, atau .webp", p.Image)
		}
		if p.ImageBack != "" && !imagePattern.MatchString(p.ImageBack) {
			add(productLines, i, "image_back %q harus kosong atau berawalan /products/ dan berakhiran .jpg, .png, atau .webp", p.ImageBack)
		}
		host, ok := LinkPlatform(p.ShopeeURL)
		switch {
		case !ok:
			add(productLines, i, "shopee_url %q harus kosong atau https ke shopee.co.id, s.shopee.co.id, id.shp.ee, shop.tiktok.com, www.tiktok.com, vt.tiktok.com, atau vm.tiktok.com", p.ShopeeURL)
		case p.Platform != "" && p.Platform != PlatformShopee && p.Platform != PlatformTikTok:
			add(productLines, i, "platform %q harus shopee atau tiktok", p.Platform)
		case p.Platform != "" && host != "" && p.Platform != host:
			add(productLines, i, "platform %q tidak cocok dengan host link %q", p.Platform, p.ShopeeURL)
		case p.Platform == "":
			p.Platform = host
		}
	}
	highlighted := 0
	for i, r := range c.Rundown {
		if strings.TrimSpace(r.Time) == "" || strings.TrimSpace(r.Title) == "" {
			add(rundownLines, i, "rundown wajib berisi time dan title")
		}
		if r.Highlight && highlighted > 0 {
			add(rundownLines, i, "highlight hanya boleh satu baris, sudah dipakai rundown ke-%d", highlighted)
		} else if r.Highlight {
			highlighted = i + 1
		}
	}
	if c.Rundown == nil {
		c.Rundown = []RundownItem{}
	}

	if len(problems) > 0 {
		return Catalog{}, fmt.Errorf("katalog tidak valid:\n  %s", strings.Join(problems, "\n  "))
	}
	return c, nil
}

func (c Catalog) Find(slug string) (Product, bool) {
	for _, p := range c.Products {
		if p.Slug == slug {
			return p, true
		}
	}
	return Product{}, false
}

// elementLines mencari nomor baris awal tiap elemen array di bawah kunci tingkat atas tertentu.
func elementLines(data []byte, key string) []int {
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil
		}
		if t != key {
			var skip json.RawMessage
			if dec.Decode(&skip) != nil {
				return nil
			}
			continue
		}
		if t, err := dec.Token(); err != nil || t != json.Delim('[') {
			return nil
		}
		var lines []int
		for dec.More() {
			lines = append(lines, lineAt(data, skipSpace(data, dec.InputOffset())))
			var skip json.RawMessage
			if dec.Decode(&skip) != nil {
				return lines
			}
		}
		return lines
	}
	return nil
}

// InputOffset menunjuk tepat setelah token sebelumnya, termasuk koma, jadi spasi dan koma dilewati dulu.
func skipSpace(data []byte, off int64) int {
	i := int(off)
	for i < len(data) && strings.ContainsRune(" \t\r\n,", rune(data[i])) {
		i++
	}
	return i
}

func lineAt(data []byte, off int) int {
	if off > len(data) {
		off = len(data)
	}
	return bytes.Count(data[:off], []byte("\n")) + 1
}

func describeJSONError(data []byte, err error) error {
	var syntax *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		return fmt.Errorf("katalog: baris %d: JSON rusak: %v", lineAt(data, int(syntax.Offset)), err)
	case errors.As(err, &typeErr):
		return fmt.Errorf("katalog: baris %d: field %q bertipe salah", lineAt(data, int(typeErr.Offset)), typeErr.Field)
	}
	// Termasuk field tak dikenal, biasanya salah ketik nama field.
	return fmt.Errorf("katalog: %v", err)
}
