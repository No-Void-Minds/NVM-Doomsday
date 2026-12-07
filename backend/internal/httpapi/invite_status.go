package httpapi

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Sama dengan CHECK invite_batches_link_code_format. Kode yang bentuknya salah tidak perlu dicari ke database
// dan diperlakukan seperti tanpa kode.
var linkCodePattern = regexp.MustCompile(`^[A-HJKMNP-Z2-9]{8}$`)

type inviteStatusResponse struct {
	// open, not_open, expired, atau closed.
	State    string     `json:"state"`
	OpensAt  *time.Time `json:"opens_at"`
	ClosesAt *time.Time `json:"closes_at"`
}

// Dipanggil amplop saat halaman dibuka. Kode diketik ulang orang dari pesan, jadi huruf kecil diterima.
func inviteStatusHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := strings.ToUpper(strings.TrimSpace(c.Query("b")))
		if !linkCodePattern.MatchString(code) {
			code = ""
		}
		st, err := deps.Registrations.InviteStatus(c.Request.Context(), code)
		if err != nil {
			internalError(c, deps.Log, "status undangan", err)
			return
		}
		// Jam tutup bisa lewat kapan saja, jadi jawaban tidak boleh disimpan cache.
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, inviteStatusResponse{State: string(st.State), OpensAt: st.OpensAt, ClosesAt: st.ClosesAt})
	}
}
