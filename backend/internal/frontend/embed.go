// Package frontend embeds the compiled SvelteKit static assets.
// The build/ directory is populated by the Docker build process:
//
//	COPY --from=frontend-builder /app/frontend/build ./build
//
// For local development, you can also run `just build-frontend` to populate it.
package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var files embed.FS

// FS returns the static file system rooted at the build output directory.
// Returns nil if the build directory contains no files (dev mode).
func FS() fs.FS {
	sub, err := fs.Sub(files, "build")
	if err != nil {
		return nil
	}
	return sub
}
