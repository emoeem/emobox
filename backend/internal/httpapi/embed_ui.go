package httpapi

import (
	"embed"
	"io/fs"
)

// The UI dist is staged at build time: `make ui` copies ../ui/dist into
// embed_ui/dist before `go build`, so the panel ships its UI inside the
// binary. When the dist has not been built (fresh clone, CI backend job) the
// placeholder page below is served instead of failing the build on an empty
// embed target.
//
//go:embed all:embed_ui/dist
var stagedUIFS embed.FS

//go:embed all:embed_ui/placeholder
var placeholderFS embed.FS

// selectEmbeddedUI prefers the production dist and falls back to the
// placeholder when the dist has not been staged. go:embed paths are relative
// to this package, so the dist root must be stripped before serving files.
func selectEmbeddedUI(staged, placeholder fs.FS) fs.FS {
	if _, err := fs.Stat(staged, "embed_ui/dist/index.html"); err == nil {
		if sub, err := fs.Sub(staged, "embed_ui/dist"); err == nil {
			return sub
		}
	}
	sub, err := fs.Sub(placeholder, "embed_ui/placeholder")
	if err != nil {
		panic(err)
	}
	return sub
}

var embeddedUI = selectEmbeddedUI(stagedUIFS, placeholderFS)
