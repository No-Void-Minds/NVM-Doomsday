//go:build integration

package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

// Lookup publik dimatikan (pendaftaran umum): kode registrasi tidak boleh bisa diambil dari luar, jadi
// rutenya 404 untuk metode apa pun, termasuk dengan data pendaftar yang benar.
func TestLookup_Publik404(t *testing.T) {
	a := newAPI(t)
	reg := a.mustRegister(p("vina", "vina"))
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		w := a.send(method, "/api/registrations/lookup", map[string]string{"account_name": "vina", "email": "vina@email.com"})
		if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), reg.Code) {
			t.Errorf("%s lookup = %d %s", method, w.Code, w.Body)
		}
	}
}
