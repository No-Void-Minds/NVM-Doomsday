package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/eventcontent"
)

// Hanya isi rundown. Sengaja tanpa id, jam simpan, atau data acara dan batch lain, karena endpoint ini publik.
type rundownItemJSON struct {
	TimeLabel string `json:"time_label"`
	Title     string `json:"title"`
	Highlight bool   `json:"highlight"`
}

type rundownBody struct {
	Items []rundownItemJSON `json:"items"`
}

func listRundown(c *gin.Context, deps Deps) (rundownBody, bool) {
	rows, err := deps.Queries.ListRundownItems(c.Request.Context())
	if err != nil {
		internalError(c, deps.Log, "ambil rundown", err)
		return rundownBody{}, false
	}
	out := rundownBody{Items: make([]rundownItemJSON, len(rows))}
	for i, r := range rows {
		out.Items[i] = rundownItemJSON{TimeLabel: r.TimeLabel, Title: r.Title, Highlight: r.Highlight}
	}
	return out, true
}

// Publik. Rundown jarang berubah, jadi boleh disimpan sebentar oleh browser dan proxy.
func publicRundownHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if body, ok := listRundown(c, deps); ok {
			c.Header("Cache-Control", "public, max-age=60")
			c.JSON(http.StatusOK, body)
		}
	}
}

func adminRundownGetHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if body, ok := listRundown(c, deps); ok {
			c.Header("Cache-Control", "no-store")
			c.JSON(http.StatusOK, body)
		}
	}
}

// Simpan seluruh rundown sekaligus: urutan kiriman jadi urutan tampil.
func adminRundownPutHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation, "Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
		var req rundownBody
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data rundown tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}
		in := make([]eventcontent.Item, len(req.Items))
		for i, it := range req.Items {
			in[i] = eventcontent.Item{TimeLabel: it.TimeLabel, Title: it.Title, Highlight: it.Highlight}
		}
		items, fieldErrs := eventcontent.ValidateItems(in)
		if len(fieldErrs) > 0 {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian rundown yang perlu dicek.",
				toFieldErrors(fieldErrs))
			return
		}
		if err := deps.Content.ReplaceRundown(c.Request.Context(), items); err != nil {
			internalError(c, deps.Log, "simpan rundown", err)
			return
		}
		if body, ok := listRundown(c, deps); ok {
			c.JSON(http.StatusOK, body)
		}
	}
}

// Form Detail acara di halaman admin: isi kartu acara di halaman undangan. Kartu membaca /api/event yang
// no-store, jadi perubahan langsung tampil.
func adminEventDetailsGetHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ev, err := deps.Queries.GetEvent(c.Request.Context())
		if err != nil {
			internalError(c, deps.Log, "ambil event_config", err)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, eventcontent.DetailsFromConfig(ev))
	}
}

func adminEventDetailsPutHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, CodeValidation, "Format kiriman tidak didukung.", nil)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<10)
		var req eventcontent.DetailsInput
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation,
				"Data detail acara tidak bisa dibaca. Muat ulang halaman, lalu coba lagi.", nil)
			return
		}
		ctx := c.Request.Context()
		// Jam kumpul tidak ada di form, tapi tetap ikut aturan urutan jam.
		ev, err := deps.Queries.GetEvent(ctx)
		if err != nil {
			internalError(c, deps.Log, "ambil event_config", err)
			return
		}
		p, fieldErrs := eventcontent.ValidateDetails(req, ev.GatherAt)
		if len(fieldErrs) > 0 {
			writeError(c, http.StatusUnprocessableEntity, CodeValidation, "Ada isian detail acara yang perlu dicek.",
				toFieldErrors(fieldErrs))
			return
		}
		updated, err := deps.Queries.UpdateEventDetails(ctx, p)
		if err != nil {
			internalError(c, deps.Log, "simpan detail acara", err)
			return
		}
		c.JSON(http.StatusOK, eventcontent.DetailsFromConfig(updated))
	}
}
