package main

import (
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"

	"dev.diomentia.space/muvult/internal/components"
	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
	"github.com/gin-gonic/gin"
)

func (app *application) mount() (http.Handler, error) {
	mux := http.NewServeMux()

	apiRouter := gin.Default()

	err := apiRouter.SetTrustedProxies(app.config.trustedProxies)
	if err != nil {
		return nil, err
	}

	api := apiRouter.Group("/api")

	api.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/text", []byte("mUvU API!\n"))
	})

	subscriptions.NewHandler(subscriptions.NewService(app.db.Subscriptions())).RegisterRoutes(api.Group("/subscription"))

	mux.Handle("/api/", apiRouter)

	if components.Frontend != nil {
		frontendServer := http.FileServerFS(components.Frontend)
		frontendHandler := func(w http.ResponseWriter, r *http.Request) {
			name := strings.TrimPrefix(r.URL.Path, "/")
			if _, err := fs.Stat(components.Frontend, name); err != nil {
				http.ServeFileFS(w, r, components.Frontend, "index.html")
				return
			}
			frontendServer.ServeHTTP(w, r)
		}
		mux.HandleFunc("/", frontendHandler)
	}

	return mux, nil
}

func (app *application) serve(h http.Handler) error {
	listener, err := net.Listen("tcp", app.config.addr)
	if err != nil {
		return err
	}
	log.Printf("Listening at %s\n", listener.Addr())

	return http.Serve(listener, h)
}

type application struct {
	config config
	db     database.Database
}

type config struct {
	addr           string
	trustedProxies []string
	database       databaseConfig
}

type databaseConfig struct {
	kind database.Kind
	dsn  string
}
