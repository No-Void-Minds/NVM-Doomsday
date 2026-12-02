package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

type summaryResponse struct {
	ConfirmedAttendees     int64 `json:"confirmed_attendees"`
	RegularRegistrations   int64 `json:"regular_registrations"`
	VipRegistrations       int64 `json:"vip_registrations"`
	CancelledRegistrations int64 `json:"cancelled_registrations"`
	// Size badan pendaftar utama yang terkonfirmasi, untuk menyiapkan merchandise. Semua size selalu
	// dikirim, termasuk yang 0, supaya tabel di halaman admin tidak berubah bentuk.
	Sizes map[string]int64 `json:"sizes"`
}

func summaryHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		sum, err := deps.Queries.CountSummary(ctx)
		if err != nil {
			internalError(c, deps.Log, "hitung ringkasan admin", err)
			return
		}
		rows, err := deps.Queries.CountSizes(ctx)
		if err != nil {
			internalError(c, deps.Log, "hitung size", err)
			return
		}

		sizes := make(map[string]int64, len(registration.Sizes))
		for _, s := range registration.Sizes {
			sizes[s] = 0
		}
		for _, r := range rows {
			sizes[r.Size] = r.Total
		}

		c.JSON(http.StatusOK, summaryResponse{
			ConfirmedAttendees:     sum.ConfirmedAttendees,
			RegularRegistrations:   sum.RegularRegistrations,
			VipRegistrations:       sum.VipRegistrations,
			CancelledRegistrations: sum.CancelledRegistrations,
			Sizes:                  sizes,
		})
	}
}
