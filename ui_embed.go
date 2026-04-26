package lumindb

import (
	"embed"
	"io/fs"
)

//go:embed all:frontend/dist
var staticFiles embed.FS

// GetStaticFiles returns the embedded static files for the frontend
func GetStaticFiles() fs.FS {
	fsys, err := fs.Sub(staticFiles, "frontend/dist")
	if err != nil {
		panic(err)
	}
	return fsys
}
