package eventcontent

import (
	"strings"
	"testing"
)

func TestValidateItems(t *testing.T) {
	ok := []Item{{TimeLabel: " 15.00 - 18.00 WIB ", Title: " Ticket exchange "}, {TimeLabel: "18.00 WIB", Title: "Show", Highlight: true}}
	got, errs := ValidateItems(ok)
	if len(errs) > 0 || got[0].TimeLabel != "15.00 - 18.00 WIB" || got[0].Title != "Ticket exchange" {
		t.Errorf("rapikan = %+v %v", got, errs)
	}
	if _, errs := ValidateItems(nil); len(errs) > 0 {
		t.Errorf("rundown kosong boleh: %v", errs)
	}

	cases := []struct {
		name  string
		items []Item
		field string
		msg   string
	}{
		{"waktu kosong", []Item{{TimeLabel: "  ", Title: "A"}}, "items[0].time_label", "Waktu wajib diisi."},
		{"judul kosong", []Item{{TimeLabel: "1", Title: ""}}, "items[0].title", "Judul wajib diisi."},
		{"waktu 41", []Item{{TimeLabel: strings.Repeat("a", 41), Title: "A"}}, "items[0].time_label", "Waktu maksimal 40 karakter."},
		{"judul 121", []Item{{TimeLabel: "1", Title: strings.Repeat("é", 121)}}, "items[0].title", "Judul maksimal 120 karakter."},
		{"karakter kontrol", []Item{{TimeLabel: "1", Title: "a\u0007b"}}, "items[0].title", "Judul berisi karakter yang tidak valid."},
		{"dua highlight", []Item{{TimeLabel: "1", Title: "A", Highlight: true}, {TimeLabel: "2", Title: "B", Highlight: true}}, "items", "Pilih paling banyak satu baris highlight."},
		{"13 baris", make13(), "items", "Rundown maksimal 12 baris."},
	}
	for _, c := range cases {
		_, errs := ValidateItems(c.items)
		if len(errs) != 1 || errs[0].Field != c.field || errs[0].Message != c.msg {
			t.Errorf("%s: %+v", c.name, errs)
		}
	}
	// Tepat 40 dan 120 karakter masih boleh, dihitung per karakter.
	if _, errs := ValidateItems([]Item{{TimeLabel: strings.Repeat("é", 40), Title: strings.Repeat("é", 120)}}); len(errs) > 0 {
		t.Errorf("batas pas: %v", errs)
	}
}

func make13() []Item {
	items := make([]Item, 13)
	for i := range items {
		items[i] = Item{TimeLabel: "1", Title: "A"}
	}
	return items
}

func TestValidateNote(t *testing.T) {
	if n, errs := ValidateNote("  Free food  "); len(errs) > 0 || n == nil || *n != "Free food" {
		t.Errorf("isi = %v %v", n, errs)
	}
	for _, empty := range []string{"", "   "} {
		if n, errs := ValidateNote(empty); len(errs) > 0 || n != nil {
			t.Errorf("%q: kosong harus jadi nil, dapat %v %v", empty, n, errs)
		}
	}
	if _, errs := ValidateNote(strings.Repeat("a", 161)); len(errs) != 1 || errs[0].Message != "Catatan acara maksimal 160 karakter." {
		t.Errorf("161 = %v", errs)
	}
	if n, errs := ValidateNote(strings.Repeat("a", 160)); len(errs) > 0 || n == nil {
		t.Errorf("160 = %v", errs)
	}
}
