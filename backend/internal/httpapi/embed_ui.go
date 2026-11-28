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

// embeddedUI prefers the staged dist and falls back to the placeholder when
// the dist has not been staged (detected by the absence of index.html).
var embeddedUI = func() fs.FS {
	if _, err := fs.Stat(stagedUIFS, "index.html"); err == nil {
		return stagedUIFS
	}
	sub, err := fs.Sub(placeholderFS, "embed_ui/placeholder")
	if err != nil {
		panic(err)
	}
	return sub
}()
