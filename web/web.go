// Package web embute os templates HTML e os arquivos estáticos no binário.
package web

import "embed"

//go:embed templates static
var FS embed.FS
