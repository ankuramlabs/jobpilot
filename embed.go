package jobpilot

import (
	"embed"
	"io/fs"
)

//go:embed all:templates
var templatesFS embed.FS

//go:embed all:static
var staticFS embed.FS

// Templates returns the embedded templates filesystem.
func Templates() fs.FS {
	return templatesFS
}

// Static returns the embedded static assets filesystem.
func Static() fs.FS {
	return staticFS
}
