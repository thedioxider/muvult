package main

import (
	"log"
	"os"

	"dev.diomentia.space/muvult/internal/util"
)

func main() {
	cfg := config{
		addr: util.EnvString("SERVE_ADDR", ":8080"),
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
