package devianter

import "testing"

func TestUrlFromMediaExtension(t *testing.T) {
	const host = "https://images-wixmp-ed30a86b8c4ca887773594c2.wixmp.com"
	tests := []struct {
		name, baseURI, wantURL, wantName string
	}{
		{"jpg", host + "/f/a/b/x.jpg", host + "/f/a/b/x.jpg/v1/fit/w_800,h_600/pic.jpg?token=tok", "pic.jpg"},
		{"jpeg", host + "/u/00238158/u20s6.jpeg", host + "/u/00238158/u20s6.jpeg/v1/fit/w_800,h_600/pic.jpeg?token=tok", "pic.jpeg"},
		{"webp", host + "/f/a/b/x.webp", host + "/f/a/b/x.webp/v1/fit/w_800,h_600/pic.webp?token=tok", "pic.webp"},
		{"gif not resized", host + "/f/a/b/x.gif", host + "/f/a/b/x.gif?token=tok", ""},
		{"GIF not resized", host + "/f/a/b/x.GIF", host + "/f/a/b/x.GIF?token=tok", ""},
		{"no extension not resized", host + "/f/a.b/x", host + "/f/a.b/x?token=tok", ""},
		{"short", "x", "x?token=tok", ""},
	}
	for _, tt := range tests {
		m := Media{BaseUri: tt.baseURI, Name: "pic", Token: []string{"tok"}}
		m.Types = append(m.Types, struct {
			T    string
			H, W int
		}{T: "fullview", W: 800, H: 600})
		gotURL, gotName := UrlFromMedia(m)
		if gotURL != tt.wantURL || gotName != tt.wantName {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tt.name, gotURL, gotName, tt.wantURL, tt.wantName)
		}
	}
}
