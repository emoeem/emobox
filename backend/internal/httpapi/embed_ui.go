package httpapi

import (
	"embed"
	"io/fs"
)

// embed_ui/ui is staged at build time: `make ui` copies ../ui/dist here before
// `go build`, so the panel ships its UI inside the binary. When the dist has
// not been built, the placeholder page below is served instead of failing the
// build on a missing embed target.
//
//go:embed all:embed_ui/ui
var embeddedUIFS embed.FS

// embeddedUI is the package-root view of the staged UI dist; serveStatic reads
// from it whenever no usable disk ui_dir is configured.
var embeddedUI = func() fs.FS {
	sub, err := fs.Sub(embeddedUIFS, "embed_ui/ui")
	if err != nil {
		// fs.Sub only fails when the prefix is not a valid name; "embed_ui/ui"
		// is a constant literal, so this branch is unreachable in practice.
		panic(err)
	}
	return sub
}()
