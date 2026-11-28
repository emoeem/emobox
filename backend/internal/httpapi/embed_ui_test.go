package httpapi

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestSelectEmbeddedUIPrefersProductionDist(t *testing.T) {
	staged := fstest.MapFS{
		"embed_ui/dist/index.html":           &fstest.MapFile{Data: []byte("production-ui")},
		"embed_ui/dist/manifest.webmanifest": &fstest.MapFile{Data: []byte("production-manifest")},
	}
	placeholder := fstest.MapFS{
		"embed_ui/placeholder/index.html": &fstest.MapFile{Data: []byte("placeholder")},
	}
	selected := selectEmbeddedUI(staged, placeholder)
	for name, want := range map[string]string{
		"index.html":           "production-ui",
		"manifest.webmanifest": "production-manifest",
	} {
		raw, err := fs.ReadFile(selected, name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if string(raw) != want {
			t.Fatalf("%s = %q, want %q", name, raw, want)
		}
	}
}

func TestSelectEmbeddedUIFallsBackToPlaceholder(t *testing.T) {
	selected := selectEmbeddedUI(
		fstest.MapFS{"embed_ui/dist/.gitignore": &fstest.MapFile{Data: []byte("\n")}},
		fstest.MapFS{"embed_ui/placeholder/index.html": &fstest.MapFile{Data: []byte("placeholder-ui")}},
	)
	raw, err := fs.ReadFile(selected, "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "placeholder-ui" {
		t.Fatalf("index.html = %q", raw)
	}
}
