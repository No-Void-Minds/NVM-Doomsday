package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Empat peserta dengan isian terpanjang masih jauh di bawah 16 KB. Body yang lebih besar pasti bukan dari formulir.
const maxRegistrationBody = 16 << 10

// Sengaja tanpa kode registrasi: pendaftar meminta nomornya ke admin lewat WhatsApp. Kode hanya ada di halaman
// admin dan export.
type registrationResponse struct {
	Type      string   `json:"type"`
	Status    string   `json:"status"`
	Attendees []string `json:"attendees"`
}

func registerHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Mewajibkan JSON memaksa browser menjalankan pemeriksaan CORS untuk kiriman dari situs lain.
		// Karena API tidak memasang header CORS, kiriman semacam itu ditolak browser.
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation,
				"Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRegistrationBody)

		var req registration.Request
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data formulir tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}

		in, fieldErrs := registration.Validate(req)
		if len(fieldErrs) > 0 {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Ada isian yang perlu dicek.", toFieldErrors(fieldErrs))
			return
		}

		res, err := deps.Registrations.Register(c.Request.Context(), in)
		var vErr *registration.ValidationError
		var dErr *registration.DuplicateError
		var timeErr *registration.InviteTimeError
		switch {
		case errors.Is(err, registration.ErrClosed):
			writeError(c, http.StatusConflict, CodeClosed, "Pendaftaran sudah ditutup.", nil)
			return
		case errors.As(err, &timeErr):
			// Batch tutup di antara membuka formulir dan menekan Kirim.
			writeInviteTimeError(c, timeErr, "attendees[0].account_name")
			return
		case errors.Is(err, registration.ErrUsernameTaken):
			writeError(c, http.StatusConflict, CodeDuplicate, registration.MsgUsernameTaken,
				[]FieldError{{Field: "attendees[0].account_name", Message: registration.MsgUsernameTaken}})
			return
		case errors.As(err, &vErr):
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Ada isian yang perlu dicek.", toFieldErrors(vErr.Fields))
			return
		case errors.As(err, &dErr):
			writeError(c, http.StatusConflict, CodeDuplicate,
				"Ada data yang sudah terdaftar.", toFieldErrors(dErr.Fields))
			return
		case err != nil:
			internalError(c, deps.Log, "simpan pendaftaran", err)
			return
		}

		// 200 untuk kiriman ulang dengan idempotency key yang sama, supaya frontend bisa membedakan
		// tapi tetap menampilkan layar sukses yang sama.
		status := http.StatusCreated
		if res.Replayed {
			status = http.StatusOK
		}

		c.JSON(status, toRegistrationResponse(res))
	}
}

func toRegistrationResponse(res registration.Result) registrationResponse {
	return registrationResponse{
		Type:      string(res.Type),
		Status:    string(res.Status),
		Attendees: res.Names,
	}
}

func toFieldErrors(in []registration.FieldError) []FieldError {
	out := make([]FieldError, len(in))
	for i, f := range in {
		out[i] = FieldError{Field: f.Field, Message: f.Message}
	}
	return out
}
