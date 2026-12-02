//go:build integration

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// runConcurrently melepas semua goroutine bersamaan, supaya pendaftaran benar-benar berebut kunci event.
func runConcurrently(n int, fn func(i int)) {
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	ready.Add(n)
	done.Add(n)
	for i := range n {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			fn(i)
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
}

// Tanpa batas kursi, pendaftaran bersamaan dengan nama undangan berbeda semuanya lolos dan terkonfirmasi.
func TestBalapan_NamaBerbedaSemuaLolos(t *testing.T) {
	a := newAPI(t)
	const n = 20
	// Respons disimpan dulu dan dibaca setelah semua selesai, karena t.Fatal tidak boleh dipanggil dari goroutine.
	responses := make([]*httptest.ResponseRecorder, n)
	bodies := make([]regBody, n)
	names := make([]string, n)
	for i := range bodies {
		names[i] = "balap" + uuid.NewString()[:8]
		bodies[i] = newReg(p(names[i], names[i]))
	}
	a.addRegular(names...)
	runConcurrently(n, func(i int) { responses[i] = a.register(bodies[i]) })
	for i, w := range responses {
		if w.Code != http.StatusCreated || decode[regResult](t, w).Status != "confirmed" {
			t.Errorf("goroutine %d = %d %s", i, w.Code, w.Body)
		}
	}
	if db := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE status = 'confirmed'`); db != n {
		t.Errorf("database mencatat %d terkonfirmasi, mau %d", db, n)
	}
}

func TestBalapan_NamaVIPSamaHanyaSatuLolos(t *testing.T) {
	a := newAPI(t)
	a.addVip("rebutan")

	const n = 10
	responses := make([]*httptest.ResponseRecorder, n)
	bodies := make([]regBody, n)
	for i := range bodies {
		name := "rebut" + uuid.NewString()[:8]
		bodies[i] = newReg(person{FullName: name, Email: name + "@email.com", AccountName: "@Rebutan"})
	}
	runConcurrently(n, func(i int) { responses[i] = a.register(bodies[i]) })
	statuses := make([]int, n)
	codes := make([]string, n)
	for i, w := range responses {
		statuses[i] = w.Code
		if w.Code == http.StatusConflict {
			codes[i] = decode[apiError](t, w).Error.Code
		}
	}

	created, taken := 0, 0
	for i, s := range statuses {
		switch {
		case s == http.StatusCreated:
			created++
		case s == http.StatusConflict && codes[i] == CodeAccountTaken:
			taken++
		default:
			t.Errorf("goroutine %d = %d %s", i, s, codes[i])
		}
	}
	if created != 1 || taken != n-1 {
		t.Errorf("%d berhasil dan %d account_taken, mau 1 dan %d", created, taken, n-1)
	}
	if db := a.env.QueryInt(t, `SELECT count(*) FROM registrations WHERE invited_account_id IS NOT NULL AND status <> 'cancelled'`); db != 1 {
		t.Errorf("database mencatat %d registrasi untuk nama VIP itu", db)
	}
}

// Dua kiriman dengan key yang sama (misalnya tombol ditekan dua kali) hanya menghasilkan satu registrasi.
func TestBalapan_IdempotencyKeySama(t *testing.T) {
	a := newAPI(t)
	a.addRegular("ganda")
	body := newReg(p("ganda", "ganda"))
	const n = 10
	responses := make([]*httptest.ResponseRecorder, n)
	runConcurrently(n, func(i int) { responses[i] = a.register(body) })
	statuses := make([]int, n)
	codes := make([]string, n)
	for i, w := range responses {
		statuses[i] = w.Code
		if w.Code < 300 {
			codes[i] = decode[regResult](t, w).Code
		}
	}
	created := 0
	for i, s := range statuses {
		switch s {
		case http.StatusCreated:
			created++
		case http.StatusOK:
		default:
			t.Errorf("goroutine %d = %d", i, s)
		}
		if codes[i] != codes[0] {
			t.Errorf("kode berbeda: %v", codes)
			break
		}
	}
	if created != 1 {
		t.Errorf("%d jawaban 201, mau tepat 1", created)
	}
	if db := a.env.QueryInt(t, `SELECT count(*) FROM registrations`); db != 1 {
		t.Errorf("%d registrasi tersimpan", db)
	}
}
