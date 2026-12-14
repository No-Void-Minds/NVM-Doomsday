package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

type cardCheckRequest struct {
	Email       string `json:"email"`
	AccountName string `json:"account_name"`
}

type cardAttendee struct {
	FullName string `json:"full_name"`
	Size     string `json:"size"`
}

// Code hanya terisi kalau admin sudah membuka kodenya (code_released_at).
type cardCheckResponse struct {
	Type      string         `json:"type"`
	Status    string         `json:"status"`
	Attendees []cardAttendee `json:"attendees"`
	Code      string         `json:"code,omitempty"`
}

// Cek kartu publik. Semua kegagalan pencocokan (termasuk isian kosong) memakai satu 404 dan satu pesan, supaya
// tidak bisa dipakai menebak email atau username yang terdaftar.
func cardCheckHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation, "Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
		var req cardCheckRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data formulir tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}
		card, err := deps.Registrations.CheckCard(c.Request.Context(), req.Email, req.AccountName)
		if errors.Is(err, registration.ErrCheckNoMatch) {
			writeError(c, http.StatusNotFound, CodeNotFound, registration.MsgCheckNoMatch, nil)
			return
		}
		if err != nil {
			internalError(c, deps.Log, "cek kartu", err)
			return
		}
		res := cardCheckResponse{Type: string(card.Type), Status: string(card.Status), Code: card.Code,
			Attendees: make([]cardAttendee, 0, len(card.Attendees))}
		for _, a := range card.Attendees {
			res.Attendees = append(res.Attendees, cardAttendee{FullName: a.FullName, Size: a.Size})
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, res)
	}
}

// POST membuka kode registrasi untuk cek kartu publik, DELETE menyembunyikannya lagi.
func releaseCodeHandler(deps Deps, released bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			writeError(c, http.StatusNotFound, CodeNotFound, "Registrasi tidak ditemukan.", nil)
			return
		}
		err = deps.Registrations.SetCodeReleased(c.Request.Context(), id, released)
		switch {
		case errors.Is(err, registration.ErrNotFound):
			writeError(c, http.StatusNotFound, CodeNotFound, "Registrasi tidak ditemukan.", nil)
		case err != nil:
			internalError(c, deps.Log, "ubah status kode", err)
		default:
			c.Status(http.StatusNoContent)
		}
	}
}
