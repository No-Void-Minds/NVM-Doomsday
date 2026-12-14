package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/export"
)

func exportHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		format := c.Query("format")
		if format != "csv" && format != "xlsx" {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Format ekspor harus csv atau xlsx.", nil)
			return
		}

		dbRows, err := deps.Queries.ListExportRows(c.Request.Context())
		if err != nil {
			internalError(c, deps.Log, "ambil data ekspor", err)
			return
		}
		rows := export.FromDB(dbRows)

		// Ditulis ke memori dulu, supaya kegagalan di tengah menghasilkan error yang jelas, bukan file setengah jadi.
		var buf bytes.Buffer
		contentType := "text/csv; charset=utf-8"
		if format == "csv" {
			err = export.WriteCSV(&buf, rows)
		} else {
			contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
			err = export.WriteXLSX(&buf, rows)
		}
		if err != nil {
			internalError(c, deps.Log, "tulis file ekspor", err)
			return
		}

		deps.Log.Info("ekspor peserta",
			"request_id", c.GetString(requestIDKey), "format", format, "rows", len(rows))
		c.Header("Content-Disposition",
			fmt.Sprintf(`attachment; filename="%s"`, export.FileName(time.Now(), format)))
		c.Data(http.StatusOK, contentType, buf.Bytes())
	}
}

// Satu baris per registrasi untuk tabel di Rekap admin. Kode hanya ada di endpoint admin dan export.
type adminRegistration struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	// Null selama kode belum dibuka untuk cek kartu publik.
	CodeReleasedAt *time.Time `json:"code_released_at"`
	Status         string     `json:"status"`
	Type           string     `json:"type"`
	FullName       string     `json:"full_name"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	TiktokUsername string     `json:"tiktok_username"`
	Guests         int        `json:"guests"`
	RegisteredAt   time.Time  `json:"registered_at"`
}

// Memakai query export supaya isi tabel Rekap dan file export selalu sama.
func adminRegistrationsHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := deps.Queries.ListExportRows(c.Request.Context())
		if err != nil {
			internalError(c, deps.Log, "ambil daftar registrasi", err)
			return
		}
		out := []adminRegistration{}
		for _, r := range rows {
			// Baris diurutkan per registrasi dengan pendaftar utama lebih dulu, jadi tamu selalu milik baris terakhir.
			if r.Position > 0 {
				out[len(out)-1].Guests++
				continue
			}
			var released *time.Time
			if r.CodeReleasedAt != nil {
				t := r.CodeReleasedAt.UTC()
				released = &t
			}
			out = append(out, adminRegistration{
				ID: r.RegistrationID.String(), Code: r.Code, CodeReleasedAt: released, Status: string(r.Status), Type: string(r.Type),
				FullName: r.FullName, Email: r.Email, Phone: r.Phone, TiktokUsername: r.TiktokUsername,
				RegisteredAt: r.CreatedAt.UTC(),
			})
		}
		// Query export urut waktu daftar terlama. Admin melihat yang terbaru di atas.
		slices.Reverse(out)
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"registrations": out})
	}
}
