package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Server struct {
	mux        *http.ServeMux
	handler    http.Handler
	httpServer *http.Server
}

func NewServer() *Server {
	return &Server{
		mux: http.NewServeMux(),
	}
}

func (s *Server) AddRoutes(register func(mux *http.ServeMux)) {
	register(s.mux)
}

func (s *Server) AddMiddleware(mw func(http.Handler) http.Handler) {
	s.handler = mw(s.mux)
}

func (s *Server) Run(port string) error {
	handler := s.handler
	if handler == nil {
		handler = s.mux
	}

	s.httpServer = &http.Server{
		Addr:    ":" + port,
		Handler: handler,
		// ReadTimeout:  10 * time.Second,
		// WriteTimeout: 10 * time.Second,
		// IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server failed to start: %w", err)
	case <-shutdown:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}
