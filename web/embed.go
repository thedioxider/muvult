//go:build !dev || frontend

package web

import "embed"

//go:embed dist
var Frontend embed.FS
