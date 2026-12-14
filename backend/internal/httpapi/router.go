package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/config"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/eventcontent"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Pinger dipisah sebagai interface supaya health check bisa diuji tanpa database sungguhan di Sprint 9.
type Pinger interface {
	Ping(ctx context.Context) error
}

type Deps struct {
	Log           *slog.Logger
	DB            Pinger
	Queries       *sqlc.Queries
	Registrations *registration.Service
	Invites       *invite.Service
	Content       *eventcontent.Service
}

func NewRouter(cfg config.Config, deps Deps) (*gin.Engine, error) {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	// Urutan penting: request ID dulu supaya tersedia untuk log, log membungkus recovery
	// supaya request yang panic tetap tercatat dengan status 500.
	r.Use(requestID(), accessLog(deps.Log), recoverJSON(deps.Log))

	// Kosong di dev. Di server diisi subnet network Docker tempat Nginx berada (Sprint 8).
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("atur trusted proxies: %w", err)
	}

	r.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, CodeNotFound, "Alamat tidak ditemukan.", nil)
	})

	api := r.Group("/api")
	api.GET("/health", healthHandler(deps))
	api.GET("/event", eventHandler(deps))
	api.GET("/event-rundown", publicRundownHandler(deps))
	api.POST("/registrations", rateLimit(newIPLimiter(6*time.Second, 10)), registerHandler(deps))
	// Batas sama dengan pendaftaran, supaya pasangan email dan username tidak bisa ditebak beruntun.
	api.POST("/registrations/check", rateLimit(newIPLimiter(6*time.Second, 10)), cardCheckHandler(deps))
	api.POST("/account-check", rateLimit(newIPLimiter(3*time.Second, 20)), accountCheckHandler(deps))
	// Batas yang sama dengan account-check, dengan penghitung sendiri.
	api.GET("/invite-status", rateLimit(newIPLimiter(3*time.Second, 20)), inviteStatusHandler(deps))
	// /api/registrations/lookup sengaja tidak ada lagi (404): kode registrasi hanya diberikan admin lewat WhatsApp.
	admin := api.Group("/admin")
	// Lebih ketat dari pendaftaran: 5 percobaan beruntun, lalu 1 per 12 detik per IP.
	admin.POST("/login", rateLimit(newIPLimiter(12*time.Second, 5)), loginHandler(cfg, deps))
	admin.POST("/logout", logoutHandler(cfg))

	authed := admin.Group("", requireAdmin(cfg))
	// Dipakai frontend untuk memutuskan menampilkan form masuk atau ringkasan.
	authed.GET("/session", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	authed.GET("/summary", summaryHandler(deps))
	authed.GET("/export", exportHandler(deps))
	authed.GET("/registrations", adminRegistrationsHandler(deps))
	authed.POST("/registrations/:id/release-code", releaseCodeHandler(deps, true))
	authed.DELETE("/registrations/:id/release-code", releaseCodeHandler(deps, false))
	authed.GET("/invites", inviteListHandler(deps))
	authed.POST("/invites", inviteAddHandler(deps))
	authed.PATCH("/invites/:id", inviteUpdateHandler(deps))
	authed.GET("/batches", batchListHandler(deps))
	authed.POST("/batches", batchCreateHandler(deps))
	authed.PATCH("/batches/:id", batchUpdateHandler(deps))
	authed.GET("/rundown", adminRundownGetHandler(deps))
	authed.PUT("/rundown", adminRundownPutHandler(deps))
	authed.GET("/event-details", adminEventDetailsGetHandler(deps))
	authed.PUT("/event-details", adminEventDetailsPutHandler(deps))

	return r, nil
}

func healthHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := deps.DB.Ping(ctx); err != nil {
			// Endpoint ini publik. Detail error (alamat, nama database) cukup di log server.
			deps.Log.Error("health: database tidak bisa dijangkau",
				"request_id", c.GetString(requestIDKey), "err", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "database": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "up"})
	}
}
