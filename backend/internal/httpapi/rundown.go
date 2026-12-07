package httpapi

import (
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
)

// Hanya field publik: link_code dan jumlah registrasi tidak ikut, supaya link batch lain tidak bocor.
type rundownBatch struct {
	Name     string    `json:"name"`
	OpensAt  time.Time `json:"opens_at"`
	ClosesAt time.Time `json:"closes_at"`
	// not_open, open, atau closed, aturan yang sama dengan pendaftaran.
	State string `json:"state"`
}

// Jadwal batch untuk bagian Rundown di halaman undangan. Batch tanpa jadwal lengkap tidak ditampilkan.
func rundownHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		batches, err := deps.Invites.ListBatches(c.Request.Context())
		if err != nil {
			internalError(c, deps.Log, "ambil rundown", err)
			return
		}
		out := []rundownBatch{}
		for _, b := range batches {
			if b.OpensAt != nil && b.ClosesAt != nil {
				out = append(out, rundownBatch{Name: b.Name, OpensAt: b.OpensAt.UTC(), ClosesAt: b.ClosesAt.UTC(), State: string(b.State)})
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].OpensAt.Before(out[j].OpensAt) })
		// Status bisa berubah di menit buka atau tutup, jadi cache cukup pendek.
		c.Header("Cache-Control", "public, max-age=60")
		c.JSON(http.StatusOK, gin.H{"batches": out})
	}
}
