package export

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
)

var t0 = time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func dbRow(code string, status sqlc.RegistrationStatus, pos int16, name string, at time.Time) sqlc.ListExportRowsRow {
	role := sqlc.AttendeeRoleGuest
	if pos == 0 {
		role = sqlc.AttendeeRolePrimary
	}
	// Hanya registrasi A punya batch, sisanya meniru data lama dari sebelum migrasi 0012.
	batch, phone, tiktok := "", "", ""
	if code == "NVM-DD-AAAAAA" {
		batch, phone, tiktok = "Batch 1", "6281234567890", "@utama_a"
	}
	var released *time.Time
	if code == "NVM-DD-AAAAAA" {
		released = &at
	}
	return sqlc.ListExportRowsRow{
		BatchName: batch, Phone: phone, TiktokUsername: tiktok, CodeReleasedAt: released,
		Code: code, Status: status, Type: sqlc.RegistrationTypeVip, CreatedAt: at,
		Role: role, Position: pos, FullName: name, Email: strings.ToLower(name) + "@email.com",
		AccountName: strings.ToLower(name), PrimaryName: "Utama " + code,
	}
}

// Urutan baris datang dari query ListExportRows (waktu daftar). Yang diuji di sini: urutan tidak diubah,
// dan baris daftar tunggu lama dari sebelum migrasi 0009 tetap terbaca labelnya.
func sampleRows() []sqlc.ListExportRowsRow {
	c, w, x := sqlc.RegistrationStatusConfirmed, sqlc.RegistrationStatusWaitlisted, sqlc.RegistrationStatusCancelled
	return []sqlc.ListExportRowsRow{
		dbRow("NVM-DD-AAAAAA", c, 0, "Andi", t0),
		dbRow("NVM-DD-AAAAAA", c, 1, "Ayu", t0),
		dbRow("NVM-DD-BBBBBB", w, 0, "Budi", t0.Add(time.Minute)),
		dbRow("NVM-DD-BBBBBB", w, 1, "Bayu", t0.Add(time.Minute)),
		dbRow("NVM-DD-BBBBBB", w, 2, "Bella", t0.Add(time.Minute)),
		dbRow("NVM-DD-CCCCCC", w, 0, "Citra", t0.Add(2*time.Minute)),
		dbRow("NVM-DD-DDDDDD", x, 0, "Dedi", t0.Add(3*time.Minute)),
	}
}

func TestFromDB_Urutan(t *testing.T) {
	rows := FromDB(sampleRows())
	want := []struct {
		code, status, role string
	}{
		{"NVM-DD-AAAAAA", "Terkonfirmasi", "Pendaftar"},
		{"NVM-DD-AAAAAA", "Terkonfirmasi", "Tamu"},
		{"NVM-DD-BBBBBB", "Daftar tunggu", "Pendaftar"},
		{"NVM-DD-BBBBBB", "Daftar tunggu", "Tamu"},
		{"NVM-DD-BBBBBB", "Daftar tunggu", "Tamu"},
		{"NVM-DD-CCCCCC", "Daftar tunggu", "Pendaftar"},
		{"NVM-DD-DDDDDD", "Batal", "Pendaftar"},
	}
	if len(rows) != len(want) {
		t.Fatalf("%d baris, mau %d", len(rows), len(want))
	}
	for i, w := range want {
		r := rows[i]
		if r.Code != w.code || r.Status != w.status || r.Role != w.role {
			t.Errorf("baris %d = %s %s %s, mau %+v", i, r.Code, r.Status, r.Role, w)
		}
		if r.Type != "VIP" {
			t.Errorf("baris %d tipe %q", i, r.Type)
		}
	}
}

func TestFromDB_Kosong(t *testing.T) {
	if rows := FromDB(nil); rows == nil || len(rows) != 0 {
		t.Errorf("FromDB(nil) = %#v, mau slice kosong", rows)
	}
}

func TestFileName_JamWIB(t *testing.T) {
	// 17.30 UTC sudah lewat tengah malam di WIB, jadi tanggalnya ikut maju.
	now := time.Date(2026, 11, 5, 17, 30, 0, 0, time.UTC)
	if got := FileName(now, "csv"); got != "nvm-doomsday-peserta-20261106-0030.csv" {
		t.Errorf("FileName = %q", got)
	}
	if got := FileName(now, "xlsx"); got != "nvm-doomsday-peserta-20261106-0030.xlsx" {
		t.Errorf("FileName = %q", got)
	}
}

func TestSafeCSVCell(t *testing.T) {
	for _, s := range []string{"=1+1", "+62812", "-2+3", "@SUM(A1)", "\tcmd", "\rcmd"} {
		if got := safeCSVCell(s); got != "'"+s {
			t.Errorf("safeCSVCell(%q) = %q, mau diawali apostrof", s, got)
		}
	}
	for _, s := range []string{"", "Budi", "budi@email.com", "a=1", "'=1", " =1"} {
		if got := safeCSVCell(s); got != s {
			t.Errorf("safeCSVCell(%q) = %q, mau tidak berubah", s, got)
		}
	}
}

func writeCSV(t *testing.T, rows []Row) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteCSV(&buf, rows); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func readCSV(t *testing.T, b []byte) [][]string {
	t.Helper()
	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, utf8BOM))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return records
}

func TestWriteCSV_BOMDanCRLF(t *testing.T) {
	b := writeCSV(t, FromDB(sampleRows()))
	if !bytes.HasPrefix(b, utf8BOM) {
		t.Fatalf("tanpa BOM UTF-8, awal file %x", b[:3])
	}
	body := b[3:]
	lines := bytes.Count(body, []byte("\r\n"))
	if lines != len(sampleRows())+1 {
		t.Errorf("%d baris CRLF, mau %d", lines, len(sampleRows())+1)
	}
	if bytes.Count(body, []byte("\n")) != lines {
		t.Error("ada akhir baris LF tanpa CR")
	}
}

func TestWriteCSV_IsiDanUrutan(t *testing.T) {
	records := readCSV(t, writeCSV(t, FromDB(sampleRows())))
	if strings.Join(records[0], "|") != strings.Join(header, "|") {
		t.Fatalf("judul kolom = %v", records[0])
	}
	codes := make([]string, 0, len(records)-1)
	for _, r := range records[1:] {
		codes = append(codes, r[0]+"/"+r[1])
	}
	want := "NVM-DD-AAAAAA/Terkonfirmasi,NVM-DD-AAAAAA/Terkonfirmasi,NVM-DD-BBBBBB/Daftar tunggu," +
		"NVM-DD-BBBBBB/Daftar tunggu,NVM-DD-BBBBBB/Daftar tunggu,NVM-DD-CCCCCC/Daftar tunggu,NVM-DD-DDDDDD/Batal"
	if got := strings.Join(codes, ","); got != want {
		t.Errorf("kode/status = %s\nmau %s", got, want)
	}
	// 10.00 UTC sama dengan 17.00 WIB.
	if records[1][9] != "2026-11-05 17:00:00" {
		t.Errorf("waktu daftar = %q", records[1][9])
	}
	if records[1][10] != "Batch 1" || records[3][10] != "" {
		t.Errorf("batch = %q, %q", records[1][10], records[3][10])
	}
	// No HP dan username ada di akhir, kosong untuk registrasi lama.
	if records[1][11] != "6281234567890" || records[1][12] != "'@utama_a" || records[3][11] != "" {
		t.Errorf("no hp dan username = %v, %v", records[1][11:], records[3][11:])
	}
	if records[1][13] != "ya" || records[3][13] != "tidak" {
		t.Errorf("kode dibuka = %q, %q", records[1][13], records[3][13])
	}
}

func TestWriteCSV_FormulaInjection(t *testing.T) {
	rows := []Row{{
		Code: "NVM-DD-AAAAAA", Status: "Terkonfirmasi", Type: "Regular", Role: "Pendaftar",
		PrimaryName: "=1+1", FullName: "+HYPERLINK(\"x\")", Email: "-1@email.com", Size: "M",
		AccountName:  "@uji2",
		RegisteredAt: t0,
	}}
	records := readCSV(t, writeCSV(t, rows))
	got := records[1]
	want := map[int]string{4: "'=1+1", 5: "'+HYPERLINK(\"x\")", 6: "'-1@email.com", 7: "M", 8: "'@uji2"}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("kolom %s = %q, mau %q", header[i], got[i], w)
		}
	}

	rows[0].FullName, rows[0].AccountName = "\tTab", "\rCR"
	got = readCSV(t, writeCSV(t, rows))[1]
	// csv.Writer dengan UseCRLF membuang CR tunggal di dalam sel, jadi yang tersisa cukup diawali apostrof.
	if got[5] != "'\tTab" || !strings.HasPrefix(got[8], "'") {
		t.Errorf("tab atau CR di awal sel tidak diberi apostrof: %q, %q", got[5], got[8])
	}
}

func TestWriteCSV_KomaDanKutip(t *testing.T) {
	rows := []Row{{Code: "NVM-DD-AAAAAA", FullName: `Budi, "Bos" Santoso`, RegisteredAt: t0}}
	records := readCSV(t, writeCSV(t, rows))
	if records[1][5] != `Budi, "Bos" Santoso` {
		t.Errorf("nama = %q", records[1][5])
	}
}

func TestWriteCSV_Kosong(t *testing.T) {
	records := readCSV(t, writeCSV(t, nil))
	if len(records) != 1 {
		t.Fatalf("%d baris, mau hanya judul kolom", len(records))
	}
}

func openXLSX(t *testing.T, rows []Row) *excelize.File {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteXLSX(&buf, rows); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestWriteXLSX_JudulTebalDanTerkunci(t *testing.T) {
	f := openXLSX(t, FromDB(sampleRows()))
	if sheets := f.GetSheetList(); len(sheets) != 1 || sheets[0] != "Peserta" {
		t.Fatalf("sheet = %v", sheets)
	}
	rows, err := f.GetRows("Peserta")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rows[0], "|") != strings.Join(header, "|") {
		t.Errorf("judul kolom = %v", rows[0])
	}
	if len(rows) != len(sampleRows())+1 {
		t.Errorf("%d baris, mau %d", len(rows), len(sampleRows())+1)
	}

	styleID, err := f.GetCellStyle("Peserta", "A1")
	if err != nil {
		t.Fatal(err)
	}
	style, err := f.GetStyle(styleID)
	if err != nil {
		t.Fatal(err)
	}
	if style.Font == nil || !style.Font.Bold {
		t.Error("judul kolom tidak tebal")
	}

	panes, err := f.GetPanes("Peserta")
	if err != nil {
		t.Fatal(err)
	}
	if !panes.Freeze || panes.YSplit != 1 {
		t.Errorf("baris judul tidak terkunci: %+v", panes)
	}
}

func TestWriteXLSX_RumusTersimpanSebagaiTeks(t *testing.T) {
	f := openXLSX(t, []Row{{Code: "NVM-DD-AAAAAA", FullName: "=1+1", AccountName: "@uji2", RegisteredAt: t0}})
	formula, err := f.GetCellFormula("Peserta", "F2")
	if err != nil {
		t.Fatal(err)
	}
	if formula != "" {
		t.Errorf("isian =1+1 tersimpan sebagai rumus %q", formula)
	}
	if v, _ := f.GetCellValue("Peserta", "F2"); v != "=1+1" {
		t.Errorf("nama = %q", v)
	}
	if v, _ := f.GetCellValue("Peserta", "I2"); v != "@uji2" {
		t.Errorf("nama akun = %q", v)
	}
}

func TestWriteXLSX_Kosong(t *testing.T) {
	f := openXLSX(t, nil)
	rows, err := f.GetRows("Peserta")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Errorf("%d baris, mau hanya judul kolom", len(rows))
	}
}

// Tipe ditulis "Regular" untuk solo. Size hanya ada di baris pendaftar utama, dan tidak ada lagi kolom Alamat.
func TestFromDB_TipeDanSize(t *testing.T) {
	primary := dbRow("NVM-DD-AAAAAA", sqlc.RegistrationStatusConfirmed, 0, "Andi", t0)
	primary.Type = sqlc.RegistrationTypeSolo
	primary.Size = sqlc.NullClothingSize{ClothingSize: sqlc.ClothingSizeXL, Valid: true}
	guest := dbRow("NVM-DD-BBBBBB", sqlc.RegistrationStatusConfirmed, 1, "Ayu", t0)

	rows := FromDB([]sqlc.ListExportRowsRow{primary, guest})
	if rows[0].Type != "Regular" || rows[0].Size != "XL" {
		t.Errorf("pendaftar utama = %+v", rows[0])
	}
	if rows[1].Type != "VIP" || rows[1].Size != "" {
		t.Errorf("tamu = %+v", rows[1])
	}

	records := readCSV(t, writeCSV(t, rows))
	if strings.Join(records[0][6:9], "|") != "Email|Size|Nama akun" || strings.Contains(strings.Join(records[0], "|"), "Alamat") {
		t.Errorf("judul kolom = %v", records[0])
	}
	if records[1][7] != "XL" || records[1][2] != "Regular" {
		t.Errorf("baris CSV = %v", records[1])
	}
	f := openXLSX(t, rows)
	if v, _ := f.GetCellValue("Peserta", "H2"); v != "XL" {
		t.Errorf("size di XLSX = %q", v)
	}
	if v, _ := f.GetCellValue("Peserta", "H3"); v != "" {
		t.Errorf("size tamu di XLSX = %q", v)
	}
}
