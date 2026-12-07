//go:build integration

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type inviteStatusBody struct {
	State    string     `json:"state"`
	OpensAt  *time.Time `json:"opens_at"`
	ClosesAt *time.Time `json:"closes_at"`
}

func (a *api) inviteStatus(code string) inviteStatusBody {
	a.t.Helper()
	w := a.send(http.MethodGet, "/api/invite-status?b="+code, nil)
	if w.Code != http.StatusOK {
		a.t.Fatalf("invite-status %q = %d %s", code, w.Code, w.Body)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		a.t.Errorf("Cache-Control = %q", cc)
	}
	return decode[inviteStatusBody](a.t, w)
}

func (a *api) linkCode(name string) string {
	a.t.Helper()
	var code string
	for _, b := range decode[struct {
		Batches []struct {
			Name     string `json:"name"`
			LinkCode string `json:"link_code"`
		} `json:"batches"`
	}](a.t, a.adminGet("/api/admin/batches")).Batches {
		if b.Name == name {
			code = b.LinkCode
		}
	}
	if len(code) != 8 {
		a.t.Fatalf("kode link batch %s = %q", name, code)
	}
	return code
}

func (a *api) adminGet(path string) *httptest.ResponseRecorder {
	a.t.Helper()
	saved := a.cookie
	if saved == nil {
		a.login()
	}
	defer func() { a.cookie = saved }()
	return a.send(http.MethodGet, path, nil)
}

func sameTime(a, b *time.Time) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b))
}

func TestInviteStatus_DenganKode(t *testing.T) {
	a := newAPI(t)
	a.newBatch("Gelombang 1", &batchOpens, &batchCloses)
	code := a.linkCode("Gelombang 1")
	// Batch lain yang selalu terbuka tidak berpengaruh pada link Gelombang 1.
	a.newBatch("Terbuka", ptr(batchOpens.Add(-48*time.Hour)), ptr(batchCloses.Add(48*time.Hour)))

	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{"sebelum buka", batchOpens.Add(-time.Second), "not_open"},
		{"terbuka", batchOpens, "open"},
		{"detik terakhir menit tutup", batchCloses.Add(59 * time.Second), "open"},
		{"setelah tutup", batchCloses.Add(time.Minute), "expired"},
	}
	for _, c := range cases {
		a.setNow(c.now)
		got := a.inviteStatus(code)
		if got.State != c.want || !sameTime(got.OpensAt, &batchOpens) || !sameTime(got.ClosesAt, &batchCloses) {
			t.Errorf("%s: %+v, mau %s", c.name, got, c.want)
		}
	}
	// Huruf kecil dan spasi dari link yang diketik ulang tetap dikenali.
	a.setNow(batchOpens)
	if got := a.inviteStatus("%20" + strings.ToLower(code)); got.State != "open" {
		t.Errorf("kode huruf kecil = %+v", got)
	}

	// is_open false mengalahkan semuanya.
	a.env.Exec(t, `UPDATE event_config SET is_open = false`)
	for _, c := range []string{code, "", "ZZZZZZZZ"} {
		if got := a.inviteStatus(c); got.State != "closed" {
			t.Errorf("is_open false, kode %q = %+v", c, got)
		}
	}
}

func TestInviteStatus_BatchTanpaJadwal(t *testing.T) {
	a := newAPI(t)
	a.newBatch("Kosong", nil, nil)
	got := a.inviteStatus(a.linkCode("Kosong"))
	if got.State != "not_open" || got.OpensAt != nil || got.ClosesAt != nil {
		t.Errorf("batch tanpa jadwal = %+v", got)
	}
	// Tanpa kode, batch tanpa jadwal tidak dihitung: belum ada batch berjadwal berarti expired tanpa tanggal.
	got = a.inviteStatus("")
	if got.State != "expired" || got.ClosesAt != nil {
		t.Errorf("tanpa kode, hanya batch kosong = %+v", got)
	}
}

func TestInviteStatus_TanpaKodeDanKodeAsing(t *testing.T) {
	a := newAPI(t)
	b1o, b1c := batchOpens, batchCloses
	b2o, b2c := batchOpens.Add(7*24*time.Hour), batchCloses.Add(7*24*time.Hour)
	b3o, b3c := batchOpens.Add(3*24*time.Hour), batchCloses.Add(10*24*time.Hour)
	a.newBatch("Satu", &b1o, &b1c)
	a.newBatch("Dua", &b2o, &b2c)
	a.newBatch("Tiga", &b3o, &b3c)

	cases := []struct {
		name          string
		now           time.Time
		state         string
		opens, closes *time.Time
	}{
		{"sebelum semua: Satu paling dekat buka", b1o.Add(-time.Hour), "not_open", &b1o, &b1c},
		{"hanya Satu terbuka", b1o, "open", &b1o, &b1c},
		{"Satu dan Tiga terbuka: Tiga tutup paling akhir", b3o, "open", &b3o, &b3c},
		{"Satu lewat, Tiga terbuka", b1c.Add(time.Minute), "open", &b3o, &b3c},
		{"semua lewat: Tiga tutup paling akhir", b3c.Add(time.Minute), "expired", &b3o, &b3c},
	}
	for _, c := range cases {
		a.setNow(c.now)
		for _, code := range []string{"", "ZZZZZZZZ", "salah"} {
			got := a.inviteStatus(code)
			if got.State != c.state || !sameTime(got.OpensAt, c.opens) || !sameTime(got.ClosesAt, c.closes) {
				t.Errorf("%s, kode %q: %+v", c.name, code, got)
			}
		}
	}
}

func TestInviteStatus_BelumAdaBatch(t *testing.T) {
	a := newAPI(t)
	if got := a.inviteStatus(""); got.State != "expired" || got.OpensAt != nil || got.ClosesAt != nil {
		t.Errorf("belum ada batch = %+v", got)
	}
}
