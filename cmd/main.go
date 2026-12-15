package main

import (
	"log"
	"os"
	"strings"

	"dev.diomentia.space/muvult/internal/util"
)

func main() {
	cfg := config{
		addr:           util.EnvString("SERVE_ADDR", "127.0.0.1:8080"),
		trustedProxies: strings.Fields(util.EnvString("TRUSTED_PROXIES", "")),
	}

	app := application{
		config: cfg,
	}

	err := app.run(app.mount())
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
