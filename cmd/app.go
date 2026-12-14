package main

import (
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *application) mountAndRun() error {
	// gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	r.Use(gin.Logger())

	r.GET("/api", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/text", []byte("mUvU\n"))
	})

	r.SetTrustedProxies(app.config.trustedProxies)

	listener, err := net.Listen("tcp", app.config.addr)
	if err != nil {
		return err
	}
	log.Printf("Listening at %s\n", listener.Addr())

	return r.RunListener(listener)
}

type application struct {
	config config
}

type config struct {
	addr           string
	trustedProxies []string
}
