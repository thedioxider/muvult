//go:build !dev || frontend

package components

import (
	"io/fs"
	"log"

	"dev.diomentia.space/muvult/web"
)

func init() {
	frontend, err := fs.Sub(web.Frontend, "dist")
	if err != nil {
		log.Fatal(err)
	}
	Frontend = frontend
}
