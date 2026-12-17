package restapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

type GracefulServer struct {
	server *http.Server
}

func newGracefulServer(server *http.Server) *GracefulServer {
	return &GracefulServer{
		server: server,
	}
}

func (g *GracefulServer) ListenAndServe() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	serverErrChannel := make(chan error, 1)

	go g.runServer(g.server, serverErrChannel)

	select {
	case signal := <-sigCh:
		slog.Info("shutting down due to OS signal", slog.String("signal", signal.String()))

		err := g.server.Shutdown(context.Background())
		if err != nil {
			slog.Error("Error shutting downHTTP server", slog.String("err", err.Error()))
		}
	case err := <-serverErrChannel:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Error listening on HTTP server", slog.String("err", err.Error()))
		}
	}
}

func (g *GracefulServer) runServer(s *http.Server, errChan chan error) {
	slog.Info("HTTP server listening", slog.String("address", s.Addr))

	err := s.ListenAndServe()
	errChan <- err
}
