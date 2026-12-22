package server

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"

	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/defaults"
	"dev.diomentia.space/muvult/internal/server/config"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Config  config.Server
	DB      database.Database
	handler http.Handler
}

func (s *Server) Mount() error {
	mux := http.NewServeMux()

	apiRouter := gin.Default()

	err := apiRouter.SetTrustedProxies(s.Config.TrustedProxies)
	if err != nil {
		return err
	}

	if err := s.registerAPI(apiRouter.Group("/api")); err != nil {
		return err
	}

	mux.Handle("/api", apiRouter)
	mux.Handle("/api/", apiRouter)

	if frontend := frontendHandler(); frontend != nil {
		mux.Handle("", frontend)
		mux.Handle("/", frontend)
	}

	s.handler = mux
	return nil
}

func (s *Server) Serve(ctx context.Context) error {
	if s.handler == nil {
		return errors.New("server is not mounted")
	}

	listener, err := net.Listen("tcp", s.Config.Addr)
	if err != nil {
		return err
	}

	srv := http.Server{Handler: s.handler}
	serveErr := make(chan error, 1) // buffer for srv to post shutdown error
	go func() {
		serveErr <- srv.Serve(listener)
	}()

	log.Printf("Listening at %s\n", listener.Addr())

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		log.Println("Shutting down server...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), defaults.ServerShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return errors.Join(err, srv.Close())
	}

	return nil
}
