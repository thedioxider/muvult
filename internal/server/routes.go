package server

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"dev.diomentia.space/muvult/internal/components"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
	"github.com/gin-gonic/gin"
)

func (s *Server) registerAPI(router *gin.RouterGroup) error {
	router.GET("", func(c *gin.Context) {
		c.String(http.StatusOK, "mUvU API!\n")
	})

	if err := s.registerSubscriptions(router.Group("/subscription")); err != nil {
		return err
	}

	return nil
}

func (s *Server) registerSubscriptions(router *gin.RouterGroup) error {
	repo, err := s.DB.Subscriptions()
	if err != nil {
		return err
	}

	service := subscriptions.NewService(repo)
	handler := subscriptions.NewHandler(service)
	handler.RegisterRoutes(router)

	return nil
}

func frontendHandler() http.HandlerFunc {
	if components.Frontend == nil {
		return nil
	}

	frontendServer := http.FileServerFS(components.Frontend)
	return func(w http.ResponseWriter, r *http.Request) {
		name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		ext := path.Ext(name)

		if ext == "" || strings.EqualFold(ext, ".html") {
			if _, err := fs.Stat(components.Frontend, name); errors.Is(err, fs.ErrNotExist) {
				http.ServeFileFS(w, r, components.Frontend, "index.html")
				return
			}
		}

		frontendServer.ServeHTTP(w, r)
	}
}
