package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

type summaryResponse struct {
	Capacity               int32 `json:"capacity"`
	ConfirmedAttendees     int64 `json:"confirmed_attendees"`
	WaitlistedAttendees    int64 `json:"waitlisted_attendees"`
	CancelledRegistrations int64 `json:"cancelled_registrations"`
	// Size badan pendaftar utama yang belum batal, dipisah per status, untuk menyiapkan merchandise.
	Sizes sizeSummary `json:"sizes"`
}

type sizeSummary struct {
	Confirmed  map[string]int64 `json:"confirmed"`
	Waitlisted map[string]int64 `json:"waitlisted"`
}

// Semua size selalu dikirim, termasuk yang 0, supaya tabel di halaman admin tidak berubah bentuk.
func emptySizes() map[string]int64 {
	m := make(map[string]int64, len(registration.Sizes))
	for _, s := range registration.Sizes {
		m[s] = 0
	}
	return m
}

func summaryHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		ev, err := deps.Queries.GetEvent(ctx)
		if err != nil {
			internalError(c, deps.Log, "ambil event_config", err)
			return
		}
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

		sizes := sizeSummary{Confirmed: emptySizes(), Waitlisted: emptySizes()}
		for _, r := range rows {
			switch r.Status {
			case sqlc.RegistrationStatusConfirmed:
				sizes.Confirmed[r.Size] = r.Total
			case sqlc.RegistrationStatusWaitlisted:
				sizes.Waitlisted[r.Size] = r.Total
			}
		}

		c.JSON(http.StatusOK, summaryResponse{
			Capacity:               ev.Capacity,
			ConfirmedAttendees:     sum.ConfirmedAttendees,
			WaitlistedAttendees:    sum.WaitlistedAttendees,
			CancelledRegistrations: sum.CancelledRegistrations,
			Sizes:                  sizes,
		})
	}
}
