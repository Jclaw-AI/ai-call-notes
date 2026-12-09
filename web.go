// Package aicallnotes embeds the demo web page.
package aicallnotes

import (
	"embed"
	"io/fs"
)

//go:embed web
var webFS embed.FS

// Static returns the files served at /.
func Static() (fs.FS, error) { return fs.Sub(webFS, "web") }
