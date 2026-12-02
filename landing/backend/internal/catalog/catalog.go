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
	Slug     string `json:"slug"`
	Category string `json:"category"`
	// Teks tebal di atas nama, misalnya "LIMITED". Kosong untuk retail.
	Label string `json:"label"`
	Name  string `json:"name"`
	// Baris kedua di kartu retail, misalnya "Charcoal - OVZ".
	Variant string `json:"variant"`
	Image   string `json:"image"`
	// Kosong berarti belum ada link. Tidak pernah dikirim ke browser; browser hanya melihat /go/{slug}.
	ShopeeURL string `json:"shopee_url"`
}

type RundownItem struct {
	Time  string `json:"time"`
	Title string `json:"title"`
}

type Catalog struct {
	Products []Product     `json:"products"`
	Rundown  []RundownItem `json:"rundown"`
}

const (
	CategoryLimited = "limited"
	CategoryRetail  = "retail"
)

// Hanya domain Shopee resmi, supaya /go tidak bisa dipakai sebagai pengalih ke situs lain.
var allowedHosts = map[string]bool{
	"shopee.co.id":   true,
	"s.shopee.co.id": true,
	"id.shp.ee":      true,
}

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	imagePattern = regexp.MustCompile(`^/products/[a-z0-9]+(-[a-z0-9]+)*\.(jpg|png|webp)$`)
)

// ValidShopeeURL: kosong (belum ada link) atau https ke host Shopee yang diizinkan.
func ValidShopeeURL(raw string) bool {
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" {
		return false
	}
	// Port tidak diizinkan sama sekali, karena link Shopee asli tidak pernah memakainya.
	if u.Port() != "" {
		return false
	}
	return allowedHosts[strings.ToLower(u.Hostname())]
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
	for i, p := range c.Products {
		switch {
		case !slugPattern.MatchString(p.Slug):
			add(productLines, i, "slug %q harus kebab-case huruf kecil, contoh cut-off-t-shirt", p.Slug)
		case seen[p.Slug] > 0:
			add(productLines, i, "slug %q sudah dipakai produk ke-%d", p.Slug, seen[p.Slug])
		default:
			seen[p.Slug] = i + 1
		}
		if p.Category != CategoryLimited && p.Category != CategoryRetail {
			add(productLines, i, "category %q harus limited atau retail", p.Category)
		}
		if strings.TrimSpace(p.Name) == "" {
			add(productLines, i, "name wajib diisi")
		}
		if !imagePattern.MatchString(p.Image) {
			add(productLines, i, "image %q harus berawalan /products/ dan berakhiran .jpg, .png, atau .webp", p.Image)
		}
		if !ValidShopeeURL(p.ShopeeURL) {
			add(productLines, i, "shopee_url %q harus kosong atau https ke shopee.co.id, s.shopee.co.id, atau id.shp.ee", p.ShopeeURL)
		}
	}
	for i, r := range c.Rundown {
		if strings.TrimSpace(r.Time) == "" || strings.TrimSpace(r.Title) == "" {
			add(rundownLines, i, "rundown wajib berisi time dan title")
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
