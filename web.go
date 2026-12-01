// Package web embeds templates and static files into the binary,
// so the server works from any working directory (e.g. on Render).
package web

import "embed"

//go:embed templates static
var Files embed.FS
