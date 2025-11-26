package server_test

import (
	"bytes"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	srv "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/server"
)

func newBufferedLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	return logger, &buf
}

func TestServer_StartAndShutdown_Graceful(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	})

	logger, buf := newBufferedLogger()
	s := srv.New("0", mux, logger) 

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.Start()
	}()

	time.Sleep(150 * time.Millisecond)

	s.Shutdown(300 * time.Millisecond)

	wg.Wait()

	logs := buf.String()
	if !bytes.Contains([]byte(logs), []byte("Starting server")) {
		t.Fatalf("expected 'Starting server' in logs, got:\n%s", logs)
	}
	if !bytes.Contains([]byte(logs), []byte("Shutting down service-courier")) {
		t.Fatalf("expected shutdown log line, got:\n%s", logs)
	}
	if !bytes.Contains([]byte(logs), []byte("Server shutdown completed successfully")) {
		t.Fatalf("expected graceful shutdown success log, got:\n%s", logs)
	}
}

func TestServer_Start_PortInUse_LogsErrorAndReturns(t *testing.T) {
	t.Parallel()

	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("listen :0: %v", err)
	}
	defer ln.Close()

	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)

	mux := http.NewServeMux()
	logger, buf := newBufferedLogger()
	s := srv.New(port, mux, logger)

	done := make(chan struct{})
	go func() {
		s.Start()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Start() did not return on port-in-use scenario")
	}

	logs := buf.String()
	if !bytes.Contains([]byte(logs), []byte("Starting server")) {
		t.Fatalf("expected 'Starting server' in logs, got:\n%s", logs)
	}
	if !bytes.Contains([]byte(logs), []byte("Server error")) {
		t.Fatalf("expected 'Server error' in logs on port conflict, got:\n%s", logs)
	}

	s.Shutdown(100 * time.Millisecond)
}
