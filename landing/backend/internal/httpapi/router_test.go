package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/landing/backend/internal/catalog"
)

func testCatalog() catalog.Catalog {
	return catalog.Catalog{
		Products: []catalog.Product{
			{Slug: "doom", Name: "DOOM", Image: "/products/retail-v2-doom-front.webp", ShopeeURL: "https://shopee.co.id/doom", Platform: "shopee"},
			{Slug: "mask", Name: "MASK", Image: "/products/retail-v2-mask-front.webp"},
			{Slug: "witch", Name: "WITCH", Image: "/products/retail-v2-witch-front.webp", ImageBack: "/products/retail-v2-witch-back.webp", ShopeeURL: "https://vt.tiktok.com/ZSabc/", Platform: "tiktok"},
			// Tidak mungkin lolos Parse, tapi dicek juga di handler.
			{Slug: "jahat", Name: "X", Image: "/products/x.webp", ShopeeURL: "https://evil.com/x"},
		},
		Rundown: []catalog.RundownItem{{Time: "19.00", Title: "Open gate"}, {Time: "20.00", Title: "Screening", Highlight: true}},
	}
}

func newTestRouter(t *testing.T) (*gin.Engine, *bytes.Buffer) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	r, err := NewRouter(Config{}, testCatalog(), slog.New(slog.NewJSONHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return r, &logs
}

func get(r http.Handler, path, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = ip + ":1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHealth(t *testing.T) {
	r, _ := newTestRouter(t)
	w := get(r, "/api/health", "10.0.0.1")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"ok"`) {
		t.Errorf("health = %d %s", w.Code, w.Body)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("X-Frame-Options") != "DENY" {
		t.Errorf("header keamanan hilang: %v", w.Header())
	}
}

func TestCatalog_TanpaLinkShopee(t *testing.T) {
	r, _ := newTestRouter(t)
	w := get(r, "/api/catalog", "10.0.0.1")
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "public, max-age=60" {
		t.Fatalf("catalog = %d, Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
	}
	if strings.Contains(w.Body.String(), "shopee.co.id") || strings.Contains(w.Body.String(), "tiktok.com") {
		t.Errorf("link toko bocor ke browser: %s", w.Body)
	}
	var body struct {
		Products []map[string]any `json:"products"`
		Rundown  []map[string]any `json:"rundown"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Products[0]["has_link"] != true || body.Products[1]["has_link"] != false {
		t.Errorf("has_link = %v / %v", body.Products[0]["has_link"], body.Products[1]["has_link"])
	}
	if body.Products[0]["platform"] != "shopee" || body.Products[2]["platform"] != "tiktok" {
		t.Errorf("platform = %v / %v", body.Products[0]["platform"], body.Products[2]["platform"])
	}
	// image_back hanya muncul di produk yang punya sisi belakang.
	if _, ok := body.Products[0]["image_back"]; ok || body.Products[2]["image_back"] != "/products/retail-v2-witch-back.webp" {
		t.Errorf("image_back = %v / %v", body.Products[0]["image_back"], body.Products[2]["image_back"])
	}
	// highlight hanya dikirim untuk baris yang disorot.
	if len(body.Rundown) != 2 || body.Rundown[0]["title"] != "Open gate" ||
		body.Rundown[0]["highlight"] != nil || body.Rundown[1]["highlight"] != true {
		t.Errorf("rundown = %v", body.Rundown)
	}
}

func TestGo_Redirect(t *testing.T) {
	r, logs := newTestRouter(t)
	cases := map[string]string{
		"/go/doom":      "https://shopee.co.id/doom",
		"/go/mask":      "/#produk",
		"/go/tidak-ada": "/#produk",
		"/go/jahat":     "/#produk",
	}
	for path, want := range cases {
		w := get(r, path, "10.0.0.2")
		if w.Code != http.StatusFound || w.Header().Get("Location") != want {
			t.Errorf("%s = %d ke %q, mau %q", path, w.Code, w.Header().Get("Location"), want)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s tanpa no-store", path)
		}
	}

	// Hanya klik yang benar-benar diteruskan yang dicatat, tanpa IP.
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("log = %q", logs)
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["slug"] != "doom" || entry["time"] == nil {
		t.Errorf("log = %v", entry)
	}
	if strings.Contains(lines[0], "10.0.0.2") {
		t.Errorf("IP tercatat: %s", lines[0])
	}
}

func TestGo_RateLimitPerIP(t *testing.T) {
	r, _ := newTestRouter(t)
	for i := range 30 {
		if w := get(r, "/go/doom", "10.0.0.3"); w.Code != http.StatusFound {
			t.Fatalf("klik ke-%d = %d", i+1, w.Code)
		}
	}
	w := get(r, "/go/doom", "10.0.0.3")
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Errorf("klik ke-31 = %d", w.Code)
	}
	// IP lain tidak ikut terkena.
	if w := get(r, "/go/doom", "10.0.0.4"); w.Code != http.StatusFound {
		t.Errorf("IP lain = %d", w.Code)
	}
	// Katalog tidak dibatasi.
	if w := get(r, "/api/catalog", "10.0.0.3"); w.Code != http.StatusOK {
		t.Errorf("catalog = %d", w.Code)
	}
}

func TestNotFound(t *testing.T) {
	r, _ := newTestRouter(t)
	if w := get(r, "/api/lain", "10.0.0.1"); w.Code != http.StatusNotFound {
		t.Errorf("rute tak dikenal = %d", w.Code)
	}
}

func TestTrustedProxiesTidakValid(t *testing.T) {
	if _, err := NewRouter(Config{TrustedProxies: []string{"bukan-ip"}}, testCatalog(), slog.Default()); err == nil {
		t.Error("proxy tidak valid diterima")
	}
}
