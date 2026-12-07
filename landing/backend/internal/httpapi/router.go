package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/landing/backend/internal/catalog"
)

type Config struct {
	Env            string
	TrustedProxies []string
}

// Ke sini pengunjung dikembalikan kalau link produk belum ada atau slug tidak dikenal.
const fallbackPath = "/#produk"

type productResponse struct {
	Slug     string `json:"slug"`
	Category string `json:"category"`
	Label    string `json:"label"`
	Name     string `json:"name"`
	Variant  string `json:"variant"`
	Image    string `json:"image"`
	// Link Shopee sendiri tidak dikirim. Browser selalu lewat /go/{slug}, supaya klik tercatat dan link bisa
	// diganti di server tanpa build ulang frontend.
	HasLink bool `json:"has_link"`
	// shopee atau tiktok, untuk nama aksesibel kartu. Kosong kalau belum ada link.
	Platform string `json:"platform"`
}

type catalogResponse struct {
	Products []productResponse     `json:"products"`
	Rundown  []catalog.RundownItem `json:"rundown"`
}

func NewRouter(cfg Config, cat catalog.Catalog, log *slog.Logger) (*gin.Engine, error) {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(securityHeaders(), recoverJSON(log))
	// Kosong di dev. Di server diisi subnet network Docker tempat Nginx berada.
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("atur trusted proxies: %w", err)
	}

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
	})

	// Katalog tidak berubah selama server jalan, jadi responsnya disiapkan sekali.
	body := toResponse(cat)
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/api/catalog", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=60")
		c.JSON(http.StatusOK, body)
	})
	// Setiap klik menulis satu baris log. Batas per IP supaya log tidak bisa dibanjiri.
	r.GET("/go/:slug", rateLimit(newIPLimiter(2*time.Second, 30)), goHandler(cat, log))
	return r, nil
}

func toResponse(cat catalog.Catalog) catalogResponse {
	out := catalogResponse{Products: make([]productResponse, len(cat.Products)), Rundown: cat.Rundown}
	for i, p := range cat.Products {
		out.Products[i] = productResponse{
			Slug: p.Slug, Category: p.Category, Label: p.Label, Name: p.Name, Variant: p.Variant, Image: p.Image,
			HasLink: p.ShopeeURL != "", Platform: p.Platform,
		}
	}
	return out
}

func goHandler(cat catalog.Catalog, log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Link keluar tidak boleh disimpan cache, supaya link yang diganti langsung berlaku.
		c.Header("Cache-Control", "no-store")
		p, ok := cat.Find(c.Param("slug"))
		// Allowlist dicek lagi di sini walau sudah dicek saat file dibaca: pengalih terbuka terlalu mahal
		// kalau sampai lolos.
		if !ok || p.ShopeeURL == "" || !catalog.ValidLinkURL(p.ShopeeURL) {
			c.Redirect(http.StatusFound, fallbackPath)
			return
		}
		// Tanpa IP dan user agent: yang dibutuhkan hanya produk mana yang diminati.
		log.Info("klik produk", "slug", p.Slug, "category", p.Category)
		c.Redirect(http.StatusFound, p.ShopeeURL)
	}
}

// Nginx sudah memasang header ini. Backend memasangnya juga untuk request yang langsung ke port backend.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// Stack trace masuk log, klien hanya menerima JSON seragam.
func recoverJSON(log *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		log.Error("panic", "panic", recovered)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
	})
}
