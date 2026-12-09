package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type eventResponse struct {
	Title      string     `json:"title"`
	FilmTitle  string     `json:"film_title"`
	CinemaName *string    `json:"cinema_name"`
	Address    *string    `json:"address"`
	City       *string    `json:"city"`
	Studio     *string    `json:"studio"`
	GatherAt   *time.Time `json:"gather_at"`
	ShowAt     *time.Time `json:"show_at"`
	// Akhir acara. Null berarti hanya jam mulai yang diketahui.
	ShowUntil     *time.Time `json:"show_until"`
	ExchangeAt    *time.Time `json:"exchange_at"`
	ExchangeUntil *time.Time `json:"exchange_until"`
	MapURL        *string    `json:"map_url"`
	MaxGuestsVIP  int16      `json:"max_guests_vip"`
	// Footnote di bawah kartu acara. Null berarti tidak tampil.
	EventNote *string `json:"event_note"`
	IsOpen    bool    `json:"is_open"`
}

func eventHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		ev, err := deps.Queries.GetEvent(ctx)
		if err != nil {
			internalError(c, deps.Log, "ambil event_config", err)
			return
		}
		// Admin bisa membuka, menutup, atau mengubah jadwal kapan saja, jadi browser dan proxy tidak boleh
		// menyimpan salinan.
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, eventResponse{
			Title:         ev.Title,
			FilmTitle:     ev.FilmTitle,
			CinemaName:    ev.CinemaName,
			Address:       ev.Address,
			City:          ev.City,
			Studio:        ev.Studio,
			GatherAt:      utc(ev.GatherAt),
			ShowAt:        utc(ev.ShowAt),
			ShowUntil:     utc(ev.ShowUntil),
			ExchangeAt:    utc(ev.ExchangeAt),
			ExchangeUntil: utc(ev.ExchangeUntil),
			MapURL:        ev.MapUrl,
			MaxGuestsVIP:  ev.MaxGuestsVip,
			EventNote:     ev.EventNote,
			IsOpen:        ev.IsOpen,
		})
	}
}

// Dikirim selalu dalam UTC supaya keluaran API tidak bergantung pada zona waktu mesin yang menjalankannya.
func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
