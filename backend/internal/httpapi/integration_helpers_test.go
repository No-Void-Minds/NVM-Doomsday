//go:build integration

package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/eventcontent"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/testdb"
)

// api membungkus router asli dengan database uji. Setiap request memakai IP berbeda, kecuali test rate limit,
// supaya batas per IP tidak ikut menggagalkan test lain.
type api struct {
	t      *testing.T
	env    *testdb.Env
	router *gin.Engine
	reg    *registration.Service
	cookie *http.Cookie
	// Jam yang dipakai service. Nol berarti waktu nyata. Diatur lewat setNow.
	now time.Time
}

// setNow menyuntikkan jam ke service pendaftaran dan daftar undangan sekaligus.
func (a *api) setNow(t time.Time) { a.now = t }

func (a *api) clock() time.Time {
	if a.now.IsZero() {
		return time.Now()
	}
	return a.now
}

// Nama batch uji yang dibuat helper. Jadwalnya sangat lebar, jadi selalu terbuka dengan jam nyata.
const testBatch = "Batch uji"

// ensureTestBatch membuat batch uji kalau belum ada, lewat migrator supaya tidak bergantung API admin.
func (a *api) ensureTestBatch() {
	a.t.Helper()
	a.env.Exec(a.t, `INSERT INTO invite_batches (name, opens_at, closes_at)
		VALUES ($1, '2000-01-01 00:00+07', '2100-01-01 00:00+07') ON CONFLICT (lower(name)) DO NOTHING`, testBatch)
}

// batchID mencari id batch lewat API admin, dengan sesi admin sementara kalau belum masuk.
func (a *api) batchID(name string) string {
	a.t.Helper()
	saved := a.cookie
	if saved == nil {
		a.login()
	}
	defer func() { a.cookie = saved }()
	list := decode[struct {
		Batches []batchResponse `json:"batches"`
	}](a.t, a.send(http.MethodGet, "/api/admin/batches", nil))
	for _, b := range list.Batches {
		if b.Name == name {
			return b.ID
		}
	}
	a.t.Fatalf("batch %q tidak ada", name)
	return ""
}

var ipSeq atomic.Uint32

func nextIP() string {
	n := ipSeq.Add(1)
	return fmt.Sprintf("10.%d.%d.%d:40000", (n>>16)&0xff, (n>>8)&0xff, n&0xff)
}

func newAPI(t *testing.T) *api {
	t.Helper()
	env := testdb.Setup(t)
	env.Reset(t)
	pool := env.AppPool(t)
	a := &api{t: t, env: env}
	// Satu service bersama untuk router dan test, keduanya membaca jam dari a.clock.
	a.reg = registration.NewService(pool)
	a.reg.Now = a.clock
	invites := invite.NewService(pool)
	invites.Now = a.clock
	r, err := NewRouter(testConfig(t), Deps{
		Log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		DB:            pool,
		Queries:       sqlc.New(pool),
		Registrations: a.reg,
		Invites:       invites,
		Content:       eventcontent.NewService(pool),
	})
	if err != nil {
		t.Fatal(err)
	}
	a.router = r
	return a
}

type reqOpt func(*http.Request)

func fromIP(addr string) reqOpt { return func(r *http.Request) { r.RemoteAddr = addr } }

func (a *api) send(method, path string, body any, opts ...reqOpt) *httptest.ResponseRecorder {
	a.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = bytes.NewBufferString(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			a.t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.RemoteAddr = nextIP()
	if a.cookie != nil {
		req.AddCookie(a.cookie)
	}
	for _, o := range opts {
		o(req)
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	return w
}

func (a *api) login() {
	a.t.Helper()
	w := a.send(http.MethodPost, "/api/admin/login", map[string]string{"password": testPassword})
	if w.Code != http.StatusNoContent {
		a.t.Fatalf("login = %d %s", w.Code, w.Body)
	}
	a.cookie = w.Result().Cookies()[0]
}

type person struct {
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	AccountName string `json:"account_name"`
	Phone       string `json:"phone,omitempty"`
	Size        string `json:"size,omitempty"`
}

type regBody struct {
	Attendees      []person `json:"attendees"`
	Consent        bool     `json:"consent"`
	IdempotencyKey string   `json:"idempotency_key"`
	Website        string   `json:"website"`
}

// Code sengaja tidak dibaca dari JSON: respons publik tidak lagi berisi kode. mustRegister dan codeOf
// mengisinya dari database supaya test admin tetap bisa memakai kode.
type regResult struct {
	Code      string   `json:"-"`
	Type      string   `json:"type"`
	Status    string   `json:"status"`
	Attendees []string `json:"attendees"`
}

type apiError struct {
	Error struct {
		Code    string       `json:"code"`
		Message string       `json:"message"`
		Fields  []FieldError `json:"fields"`
	} `json:"error"`
}

func p(name, account string) person {
	return person{FullName: name, Email: name + "@email.com", AccountName: account}
}

// codeOf mengambil kode registrasi dari database lewat idempotency key, karena respons publik tidak memuatnya.
func (a *api) codeOf(body regBody) string {
	a.t.Helper()
	return a.env.QueryString(a.t, `SELECT code FROM registrations WHERE idempotency_key = $1`, body.IdempotencyKey)
}

// newReg melengkapi size yang kosong (wajib untuk pendaftar utama sejak Sprint 13, dan untuk tamu sejak migrasi
// 0019) dan No HP pendaftar utama (wajib sejak 0020). Test yang menguji isian kosong menyusun regBody sendiri.
func newReg(people ...person) regBody {
	for i := range people {
		if people[i].Size == "" {
			people[i].Size = "M"
		}
	}
	if len(people) > 0 && people[0].Phone == "" {
		people[0].Phone = "0812 3456 7890"
	}
	return regBody{Attendees: people, Consent: true, IdempotencyKey: uuid.NewString()}
}

func (a *api) register(body regBody, opts ...reqOpt) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(http.MethodPost, "/api/registrations", body, opts...)
}

// mustRegister untuk menyiapkan keadaan: gagal di sini berarti test-nya sendiri yang salah susun.
// Batch uji (selalu terbuka) dibuat; pendaftaran terbuka untuk umum, jadi tidak perlu undangan. Test VIP
// memanggil addVip lebih dulu.
func (a *api) mustRegister(people ...person) regResult {
	a.t.Helper()
	a.ensureTestBatch()
	body := newReg(people...)
	w := a.register(body)
	if w.Code != http.StatusCreated {
		a.t.Fatalf("pendaftaran %v = %d %s", people, w.Code, w.Body)
	}
	res := decode[regResult](a.t, w)
	res.Code = a.codeOf(body)
	return res
}

// invite menambah nama ke daftar lewat API admin asli, seperti yang dilakukan admin. Batch uji ikut dibuat
// supaya nama itu langsung bisa mendaftar.
func (a *api) invite(tier string, names ...string) inviteAdd {
	a.t.Helper()
	a.ensureTestBatch()
	return a.addNames(tier, names...)
}

// addNames tanpa batch uji, untuk test yang mengatur jadwal batch sendiri.
func (a *api) addNames(tier string, names ...string) inviteAdd {
	a.t.Helper()
	saved := a.cookie
	if saved == nil {
		a.login()
	}
	w := a.send(http.MethodPost, "/api/admin/invites", map[string]any{"tier": tier, "names": names})
	if w.Code != http.StatusOK {
		a.t.Fatalf("tambah %s %v = %d %s", tier, names, w.Code, w.Body)
	}
	a.cookie = saved
	return decode[inviteAdd](a.t, w)
}

func (a *api) addVip(names ...string)     { a.t.Helper(); a.invite("vip", names...) }
func (a *api) addRegular(names ...string) { a.t.Helper(); a.invite("regular", names...) }

type inviteAdd struct {
	Added       []string `json:"added"`
	Reactivated []string `json:"reactivated"`
	Existing    []string `json:"existing"`
	Rejected    []struct {
		AccountName string `json:"account_name"`
		Message     string `json:"message"`
	} `json:"rejected"`
	Similar []struct {
		AccountName string   `json:"account_name"`
		SimilarTo   []string `json:"similar_to"`
	} `json:"similar"`
}

func (a *api) cancel(code string) {
	a.t.Helper()
	if _, err := a.reg.Cancel(a.t.Context(), code); err != nil {
		a.t.Fatalf("batalkan %s: %v", code, err)
	}
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("respons %d bukan JSON yang diharapkan: %s", w.Code, w.Body)
	}
	return v
}

func expectError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) apiError {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d, mau %d: %s", w.Code, status, w.Body)
	}
	e := decode[apiError](t, w)
	if e.Error.Code != code {
		t.Fatalf("kode error = %q, mau %q: %s", e.Error.Code, code, w.Body)
	}
	return e
}

func fieldMessage(e apiError, field string) string {
	for _, f := range e.Error.Fields {
		if f.Field == field {
			return f.Message
		}
	}
	return ""
}
