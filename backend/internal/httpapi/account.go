package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Satu nama akun jauh di bawah 1 KB.
const maxAccountCheckBody = 1 << 10

type accountCheckRequest struct {
	AccountName string `json:"account_name"`
}

// Hanya tier, tanpa status terdaftar atau jadwal: cukup untuk memunculkan blok tamu VIP di formulir.
type accountCheckResponse struct {
	// "vip" atau "regular". Tidak ketemu dan ambigu sama-sama "regular".
	Tier string `json:"tier"`
	// Hanya untuk VIP: batas tamu saat ini, supaya formulir tidak perlu menebak.
	MaxGuests *int16 `json:"max_guests,omitempty"`
	// Menit terakhir batch masih terbuka (berlaku sampai akhir menit itu).
	ClosesAt time.Time `json:"closes_at"`
}

// Batch belum buka atau sudah tutup: 403 dengan kode berbeda, supaya frontend bisa menampilkan pesannya di
// kolom username. Dipakai account-check dan pendaftaran.
func writeInviteTimeError(c *gin.Context, e *registration.InviteTimeError, field string) {
	code := CodeInviteNotOpen
	if e.State == registration.BatchClosed {
		code = CodeInviteExpired
	}
	writeError(c, http.StatusForbidden, code, e.Message(), []FieldError{{Field: field, Message: e.Message()}})
}

// Cek VIP saat kolom username TikTok selesai diisi. POST, bukan GET, supaya username tidak tercatat di URL. JSON wajib dengan alasan yang sama
// seperti pendaftaran: kiriman dari situs lain ditahan pemeriksaan CORS browser.
func accountCheckHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation,
				"Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAccountCheckBody)

		var req accountCheckRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data formulir tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}

		account, fieldErrs := registration.ValidateUsername(req.AccountName)
		if len(fieldErrs) > 0 {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Ada isian yang perlu dicek.", toFieldErrors(fieldErrs))
			return
		}

		check, err := deps.Registrations.CheckAccount(c.Request.Context(), account)
		var timeErr *registration.InviteTimeError
		switch {
		case errors.As(err, &timeErr):
			writeInviteTimeError(c, timeErr, "account_name")
			return
		case err != nil:
			internalError(c, deps.Log, "cek username VIP", err)
			return
		}
		res := accountCheckResponse{Tier: "regular", ClosesAt: check.ClosesAt.UTC()}
		if check.VIP {
			ev, err := deps.Queries.GetEvent(c.Request.Context())
			if err != nil {
				internalError(c, deps.Log, "ambil event_config", err)
				return
			}
			res.Tier = "vip"
			res.MaxGuests = &ev.MaxGuestsVip
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, res)
	}
}
