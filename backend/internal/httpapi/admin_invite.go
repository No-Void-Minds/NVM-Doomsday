package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
)

// 500 nama x 50 karakter, ditambah tanda kutip dan koma, masih di bawah batas ini.
const maxInviteBody = 64 << 10

type inviteAccountResponse struct {
	ID               string    `json:"id"`
	AccountName      string    `json:"account_name"`
	Tier             string    `json:"tier"`
	BatchID          string    `json:"batch_id"`
	BatchName        string    `json:"batch_name"`
	IsActive         bool      `json:"is_active"`
	RegistrationCode *string   `json:"registration_code"`
	CreatedAt        time.Time `json:"created_at"`
}

type inviteAddRequest struct {
	Tier    string   `json:"tier"`
	BatchID string   `json:"batch_id"`
	Names   []string `json:"names"`
}

var batchField = []FieldError{{Field: "batch_id", Message: "Pilih batch untuk nama ini."}}

type inviteRejectedResponse struct {
	AccountName string `json:"account_name"`
	Message     string `json:"message"`
}

type inviteAddResponse struct {
	Added       []string                 `json:"added"`
	Reactivated []string                 `json:"reactivated"`
	Existing    []string                 `json:"existing"`
	Rejected    []inviteRejectedResponse `json:"rejected"`
}

// Tepat satu field diisi: is_active untuk aktif atau nonaktif, tier untuk pindah daftar, batch_id untuk
// pindah batch.
type inviteUpdateRequest struct {
	IsActive *bool   `json:"is_active"`
	Tier     *string `json:"tier"`
	BatchID  *string `json:"batch_id"`
}

func (r inviteUpdateRequest) fields() int {
	n := 0
	for _, set := range []bool{r.IsActive != nil, r.Tier != nil, r.BatchID != nil} {
		if set {
			n++
		}
	}
	return n
}

var tierField = []FieldError{{Field: "tier", Message: "Pilih daftar Regular atau VIP."}}

func inviteListHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		accounts, err := deps.Invites.List(c.Request.Context())
		if err != nil {
			internalError(c, deps.Log, "ambil daftar undangan", err)
			return
		}
		out := make([]inviteAccountResponse, len(accounts))
		for i, a := range accounts {
			out[i] = inviteAccountResponse{
				ID:          a.ID.String(),
				AccountName: a.Name,
				Tier:        string(a.Tier),
				BatchID:     a.BatchID.String(),
				BatchName:   a.BatchName,
				IsActive:    a.Active,
				CreatedAt:   a.CreatedAt.UTC(),
			}
			if a.RegistrationCode != "" {
				code := a.RegistrationCode
				out[i].RegistrationCode = &code
			}
		}
		c.JSON(http.StatusOK, gin.H{"accounts": out})
	}
}

func inviteAddHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation, "Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxInviteBody)

		var req inviteAddRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Daftar nama tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}
		tier, ok := invite.ParseTier(req.Tier)
		if !ok {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.", tierField)
			return
		}
		batchID, err := uuid.Parse(req.BatchID)
		if err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.", batchField)
			return
		}
		if !hasNonBlank(req.Names) {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.",
				[]FieldError{{Field: "names", Message: "Isi minimal satu nama akun."}})
			return
		}

		rep, err := deps.Invites.Add(c.Request.Context(), tier, batchID, req.Names)
		if errors.Is(err, invite.ErrBatchNotFound) {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.", batchField)
			return
		}
		if errors.Is(err, invite.ErrTooMany) {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.",
				[]FieldError{{Field: "names", Message: "Maksimal 500 nama sekali tambah. Bagi jadi beberapa kali."}})
			return
		}
		if err != nil {
			internalError(c, deps.Log, "tambah nama undangan", err)
			return
		}

		rejected := make([]inviteRejectedResponse, len(rep.Rejected))
		for i, r := range rep.Rejected {
			rejected[i] = inviteRejectedResponse{AccountName: r.Name, Message: r.Message}
		}
		c.JSON(http.StatusOK, inviteAddResponse{
			Added:       rep.Added,
			Reactivated: rep.Reactivated,
			Existing:    rep.Existing,
			Rejected:    rejected,
		})
	}
}

func inviteUpdateHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation, "Format kiriman tidak didukung.", nil)
			return
		}
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			writeError(c, http.StatusNotFound, CodeNotFound, "Nama akun tidak ditemukan.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)

		var req inviteUpdateRequest
		if err := c.ShouldBindJSON(&req); err != nil || req.fields() != 1 {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.",
				[]FieldError{{Field: "is_active", Message: "Pilih aktif, nonaktif, pindah daftar, atau pindah batch."}})
			return
		}

		ctx := c.Request.Context()
		switch {
		case req.Tier != nil:
			tier, ok := invite.ParseTier(*req.Tier)
			if !ok {
				writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.", tierField)
				return
			}
			_, err = deps.Invites.Move(ctx, id, tier)
		case req.BatchID != nil:
			batchID, perr := uuid.Parse(*req.BatchID)
			if perr != nil {
				writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.", batchField)
				return
			}
			_, err = deps.Invites.MoveBatch(ctx, id, batchID)
		default:
			_, err = deps.Invites.SetActive(ctx, id, *req.IsActive)
		}
		switch {
		case errors.Is(err, invite.ErrNotFound):
			writeError(c, http.StatusNotFound, CodeNotFound, "Nama akun tidak ditemukan.", nil)
		case errors.Is(err, invite.ErrBatchNotFound):
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian yang perlu dicek.", batchField)
		case errors.Is(err, invite.ErrInUse):
			writeError(c, http.StatusConflict, CodeInviteInUse,
				"Nama ini sedang dipakai registrasi aktif, jadi tidak bisa dipindah. Batalkan registrasinya dulu.", nil)
		case errors.Is(err, invite.ErrBatchInUse):
			writeError(c, http.StatusConflict, CodeInviteInUse,
				"Nama ini sedang dipakai registrasi aktif, jadi tidak bisa dipindah ke batch lain. Batalkan registrasinya dulu.", nil)
		case errors.Is(err, invite.ErrSameTier):
			writeError(c, http.StatusConflict, CodeValidation, "Nama ini sudah ada di daftar itu.", nil)
		case err != nil:
			internalError(c, deps.Log, "ubah nama undangan", err)
		default:
			c.Status(http.StatusNoContent)
		}
	}
}

func hasNonBlank(names []string) bool {
	for _, n := range names {
		if strings.TrimSpace(n) != "" {
			return true
		}
	}
	return false
}
