//go:build !dev || frontend

package components

import (
	"io/fs"

	"dev.diomentia.space/muvult/web"
)

func init() {
	frontend, err := fs.Sub(web.Frontend, "dist")
	if err != nil {
		panic(err)
	}
	Frontend = frontend
}
