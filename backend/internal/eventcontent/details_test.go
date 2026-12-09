package eventcontent

import (
	"net/url"
	"testing"
)

func TestIsGoogleMaps(t *testing.T) {
	ok := []string{
		"https://maps.app.goo.gl/abc",
		"https://www.google.com/maps/place/CGV",
		"https://google.co.id/maps?q=cgv",
		"https://maps.google.com/?q=cgv",
		"https://goo.gl/maps/abc",
	}
	bad := []string{
		"https://www.google.com/search?q=cgv",
		"https://google.com/mapsevil",
		"https://evil.example/maps",
		"https://maps.google.com.evil.example/",
		"https://user@maps.google.com/",
		"https://maps.google.com:8443/",
	}
	for _, v := range ok {
		if u, _ := url.Parse(v); !isGoogleMaps(u) {
			t.Errorf("%s ditolak", v)
		}
	}
	for _, v := range bad {
		if u, _ := url.Parse(v); isGoogleMaps(u) {
			t.Errorf("%s diterima", v)
		}
	}
}
