package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

// Empat peserta dengan isian terpanjang masih jauh di bawah 16 KB. Body yang lebih besar pasti bukan dari formulir.
const maxRegistrationBody = 16 << 10

type registrationResponse struct {
	Code      string   `json:"code"`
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
		var dErr *registration.DuplicateEmailError
		var timeErr *registration.InviteTimeError
		switch {
		case errors.Is(err, registration.ErrClosed):
			writeError(c, http.StatusConflict, CodeClosed, "Pendaftaran sudah ditutup.", nil)
			return
		case errors.As(err, &timeErr):
			// Biasanya batch tutup di antara cek nama dan tombol Kirim.
			writeInviteTimeError(c, timeErr, "attendees[0].account_name")
			return
		case errors.Is(err, registration.ErrNotInvited):
			// Nama dinonaktifkan admin di antara cek dan kirim.
			writeError(c, http.StatusNotFound, CodeNotInvited, registration.MsgNotInvited,
				[]FieldError{{Field: "attendees[0].account_name", Message: registration.MsgNotInvited}})
			return
		case errors.Is(err, registration.ErrAmbiguous):
			writeError(c, http.StatusConflict, CodeAmbiguous, registration.MsgAmbiguous,
				[]FieldError{{Field: "attendees[0].account_name", Message: registration.MsgAmbiguous}})
			return
		case errors.Is(err, registration.ErrAccountTaken):
			writeError(c, http.StatusConflict, CodeAccountTaken, registration.MsgAccountTaken,
				[]FieldError{{Field: "attendees[0].account_name", Message: registration.MsgAccountTaken}})
			return
		case errors.As(err, &vErr):
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Ada isian yang perlu dicek.", toFieldErrors(vErr.Fields))
			return
		case errors.As(err, &dErr):
			writeError(c, http.StatusConflict, CodeDuplicateEmail,
				"Ada email yang sudah terdaftar.", toFieldErrors(dErr.Fields))
			return
		case err != nil:
			internalError(c, deps.Log, "simpan pendaftaran", err)
			return
		}

		// 200 untuk kiriman ulang dengan idempotency key yang sama, supaya frontend bisa membedakan
		// tapi tetap menampilkan kartu akses yang sama.
		status := http.StatusCreated
		if res.Replayed {
			status = http.StatusOK
		}

		c.JSON(status, toRegistrationResponse(res))
	}
}

// Dipakai juga oleh lookup, supaya kartu yang dibuka lagi persis sama dengan setelah mendaftar.
func toRegistrationResponse(res registration.Result) registrationResponse {
	return registrationResponse{
		Code:      res.Code,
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
