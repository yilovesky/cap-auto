package server

import (
	"context"
	"fmt"
	"net/http"

	"cap-auto/internal/config"
)

type Server struct {
	cfg config.Config
	http *http.Server
}

func New(cfg config.Config) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	s := &http.Server{Addr: cfg.Addr(), Handler: mux}
	return &Server{cfg: cfg, http: s}
}

func (s *Server) Start() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s *Server) String() string {
	return fmt.Sprintf("server listening on %s", s.cfg.Addr())
}
