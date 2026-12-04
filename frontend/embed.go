package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var assets embed.FS

// FS contains the built frontend assets.
var FS fs.FS = assets
