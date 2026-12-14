package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Nama akun dan email jauh di bawah 1 KB.
const maxLookupBody = 1 << 10

const msgLookupLimited = "Terlalu banyak percobaan. Coba lagi beberapa menit lagi."

type lookupRequest struct {
	AccountName string `json:"account_name"`
	Email       string `json:"email"`
}

// Lebih ketat dari account-check karena jawabannya membuka kartu: 5 percobaan, lalu 1 per 2 menit (sekitar
// 5 per 10 menit). Dibatasi per IP dan juga per nama akun, supaya satu akun tidak bisa ditebak emailnya
// dari banyak IP.
func newLookupLimiters() (perIP, perAccount *ipLimiter) {
	return newIPLimiter(2*time.Minute, 5), newIPLimiter(2*time.Minute, 5)
}

func lookupHandler(deps Deps, perIP, perAccount *ipLimiter) gin.HandlerFunc {
	limited := func(c *gin.Context) {
		c.Header("Retry-After", "120")
		writeError(c, http.StatusTooManyRequests, CodeRateLimited, msgLookupLimited, nil)
	}
	return func(c *gin.Context) {
		if !perIP.allow(c.ClientIP()) {
			limited(c)
			return
		}
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation,
				"Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxLookupBody)

		var req lookupRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data formulir tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}
		account, email, fieldErrs := registration.ValidateLookup(req.AccountName, req.Email)
		if len(fieldErrs) > 0 {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Ada isian yang perlu dicek.", toFieldErrors(fieldErrs))
			return
		}
		if !perAccount.allow("akun:" + registration.NormalizeAccount(account)) {
			limited(c)
			return
		}

		c.Header("Cache-Control", "no-store")
		res, err := deps.Registrations.Lookup(c.Request.Context(), account, email)
		switch {
		case errors.Is(err, registration.ErrNoMatch):
			// Tanpa email di log, cukup tanda ada percobaan yang gagal.
			deps.Log.Info("lihat kartu: tidak cocok", "request_id", c.GetString(requestIDKey))
			writeError(c, http.StatusNotFound, CodeNotFound, registration.MsgNoMatch, nil)
			return
		case err != nil:
			internalError(c, deps.Log, "lihat kartu", err)
			return
		}
		deps.Log.Info("lihat kartu: cocok", "request_id", c.GetString(requestIDKey), "code", res.Code)
		c.JSON(http.StatusOK, toRegistrationResponse(res))
	}
}
