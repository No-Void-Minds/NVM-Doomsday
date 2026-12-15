package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

type checkinAttendee struct {
	FullName string `json:"full_name"`
	// Kosong untuk tamu dari registrasi sebelum migrasi 0019.
	Size string `json:"size"`
}

type checkinResult struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`
	Type        string     `json:"type"`
	Status      string     `json:"status"`
	CheckedInAt *time.Time `json:"checked_in_at"`
	// Indeks 0 pendaftar utama, sisanya tamu.
	Attendees []checkinAttendee `json:"attendees"`
}

type checkinSummary struct {
	CheckedIn int64 `json:"checked_in"`
	Total     int64 `json:"total"`
}

type checkinSearchResponse struct {
	Results []checkinResult `json:"results"`
	Summary checkinSummary  `json:"summary"`
}

type checkinResponse struct {
	CheckedInAt time.Time `json:"checked_in_at"`
	// true kalau registrasi sudah check-in sebelumnya: waktu yang dikirim adalah waktu pertama.
	Already bool           `json:"already"`
	Summary checkinSummary `json:"summary"`
}

// likeEscape: isian admin dipakai sebagai teks biasa di LIKE, bukan pola.
var likeEscape = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func countCheckin(c *gin.Context, deps Deps) (checkinSummary, bool) {
	n, err := deps.Queries.CountCheckin(c.Request.Context())
	if err != nil {
		internalError(c, deps.Log, "hitung check-in", err)
		return checkinSummary{}, false
	}
	return checkinSummary{CheckedIn: n.CheckedInAttendees, Total: n.TotalAttendees}, true
}

// GET /api/admin/checkin?q=: hasil pencarian (maksimal 20) dan ringkasan kehadiran. q kosong hanya ringkasan.
func checkinSearchHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		res := checkinSearchResponse{Results: []checkinResult{}}
		q := likeEscape.Replace(strings.TrimSpace(c.Query("q")))
		if q != "" {
			if len(q) > 100 {
				q = q[:100]
			}
			rows, err := deps.Queries.SearchCheckin(ctx, sqlc.SearchCheckinParams{
				CodePattern: "%" + strings.ToUpper(q) + "%",
				NamePattern: "%" + strings.ToLower(q) + "%",
			})
			if err != nil {
				internalError(c, deps.Log, "cari check-in", err)
				return
			}
			ids := make([]uuid.UUID, len(rows))
			byID := make(map[uuid.UUID]int, len(rows))
			for i, r := range rows {
				ids[i] = r.ID
				byID[r.ID] = i
				res.Results = append(res.Results, checkinResult{
					ID: r.ID.String(), Code: r.Code, Type: string(r.Type), Status: string(r.Status),
					CheckedInAt: utc(r.CheckedInAt), Attendees: []checkinAttendee{},
				})
			}
			people, err := deps.Queries.ListAttendeesOf(ctx, ids)
			if err != nil {
				internalError(c, deps.Log, "ambil peserta check-in", err)
				return
			}
			for _, p := range people {
				r := &res.Results[byID[p.RegistrationID]]
				r.Attendees = append(r.Attendees, checkinAttendee{FullName: p.FullName, Size: string(p.Size.ClothingSize)})
			}
		}
		var ok bool
		if res.Summary, ok = countCheckin(c, deps); !ok {
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, res)
	}
}

// POST check-in (idempoten), DELETE membatalkannya untuk salah tekan.
func checkinHandler(deps Deps, checkIn bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			writeError(c, http.StatusNotFound, CodeNotFound, "Registrasi tidak ditemukan.", nil)
			return
		}
		if !checkIn {
			n, err := deps.Queries.UndoCheckIn(ctx, id)
			switch {
			case err != nil:
				internalError(c, deps.Log, "batal check-in", err)
			case n == 0:
				writeError(c, http.StatusNotFound, CodeNotFound, "Registrasi tidak ditemukan.", nil)
			default:
				deps.Log.Info("batal check-in", "request_id", c.GetString(requestIDKey), "registration_id", id)
				c.Status(http.StatusNoContent)
			}
			return
		}

		row, err := deps.Queries.CheckIn(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			// Tidak ada baris: registrasi tidak ada, atau batal.
			status, err := deps.Queries.GetRegistrationStatus(ctx, id)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				writeError(c, http.StatusNotFound, CodeNotFound, "Registrasi tidak ditemukan.", nil)
			case err != nil:
				internalError(c, deps.Log, "cek status registrasi", err)
			case status == sqlc.RegistrationStatusCancelled:
				writeError(c, http.StatusConflict, CodeRegistrationCancelled, "Registrasi batal tidak bisa check-in.", nil)
			default:
				internalError(c, deps.Log, "check-in", errors.New("baris hilang"))
			}
			return
		}
		if err != nil || row.CheckedInAt == nil {
			internalError(c, deps.Log, "check-in", err)
			return
		}
		summary, ok := countCheckin(c, deps)
		if !ok {
			return
		}
		deps.Log.Info("check-in", "request_id", c.GetString(requestIDKey), "registration_id", id, "already", row.Already)
		c.JSON(http.StatusOK, checkinResponse{CheckedInAt: row.CheckedInAt.UTC(), Already: row.Already, Summary: summary})
	}
}
