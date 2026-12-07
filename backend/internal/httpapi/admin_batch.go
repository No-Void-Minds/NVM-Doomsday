package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
)

type batchResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kode link undangan batch: /?b={link_code}. Origin ditambahkan halaman admin dari alamatnya sendiri.
	LinkCode string     `json:"link_code"`
	OpensAt  *time.Time `json:"opens_at"`
	ClosesAt *time.Time `json:"closes_at"`
	// not_open, open, atau closed. Dihitung server dengan aturan yang sama dengan pendaftaran.
	State               string `json:"state"`
	ActiveNames         int64  `json:"active_names"`
	ActiveRegistrations int64  `json:"active_registrations"`
	ConfirmedAttendees  int64  `json:"confirmed_attendees"`
}

// Jadwal dikirim RFC 3339 (frontend menambahkan +07:00), null berarti dikosongkan. POST dan PATCH memakai
// bentuk yang sama: ketiga field selalu dikirim, jadi PATCH mengganti nama dan jadwal sekaligus.
type batchRequest struct {
	Name     string     `json:"name"`
	OpensAt  *time.Time `json:"opens_at"`
	ClosesAt *time.Time `json:"closes_at"`
}

func batchListHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		batches, err := deps.Invites.ListBatches(c.Request.Context())
		if err != nil {
			internalError(c, deps.Log, "ambil daftar batch", err)
			return
		}
		out := make([]batchResponse, len(batches))
		for i, b := range batches {
			out[i] = batchResponse{
				ID: b.ID.String(), Name: b.Name, LinkCode: b.LinkCode, OpensAt: utc(b.OpensAt), ClosesAt: utc(b.ClosesAt),
				State: string(b.State), ActiveNames: b.ActiveNames, ActiveRegistrations: b.ActiveRegistrations,
				ConfirmedAttendees: b.ConfirmedAttendees,
			}
		}
		c.JSON(http.StatusOK, gin.H{"batches": out})
	}
}

func batchCreateHandler(deps Deps) gin.HandlerFunc {
	return batchWrite(deps, func(c *gin.Context, in invite.BatchInput) error {
		b, err := deps.Invites.CreateBatch(c.Request.Context(), in)
		if err == nil {
			// 201 tanpa isi dianggap rusak oleh klien (hanya 204 yang boleh kosong), jadi id ikut dikirim.
			c.JSON(http.StatusCreated, gin.H{"id": b.ID})
		}
		return err
	})
}

func batchUpdateHandler(deps Deps) gin.HandlerFunc {
	return batchWrite(deps, func(c *gin.Context, in invite.BatchInput) error {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			return invite.ErrBatchNotFound
		}
		_, err = deps.Invites.UpdateBatch(c.Request.Context(), id, in)
		if err == nil {
			c.Status(http.StatusNoContent)
		}
		return err
	})
}

func batchWrite(deps Deps, save func(*gin.Context, invite.BatchInput) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation, "Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
		var req batchRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data batch tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}

		err := save(c, invite.BatchInput{Name: req.Name, OpensAt: req.OpensAt, ClosesAt: req.ClosesAt})
		var bErr *invite.BatchError
		switch {
		case errors.As(err, &bErr):
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, bErr.Message,
				[]FieldError{{Field: "batch", Message: bErr.Message}})
		case errors.Is(err, invite.ErrBatchNotFound):
			writeError(c, http.StatusNotFound, CodeNotFound, "Batch tidak ditemukan.", nil)
		case err != nil:
			internalError(c, deps.Log, "simpan batch", err)
		}
	}
}
