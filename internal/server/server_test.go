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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	srv "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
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
	assert.Contains(t, logs, "Starting server")
	assert.Contains(t, logs, "Shutting down service-courier")
	assert.Contains(t, logs, "Server shutdown completed successfully")
}

func TestServer_Start_PortInUse_LogsErrorAndReturns(t *testing.T) {
	t.Parallel()

	ln, err := net.Listen("tcp", ":0")
	require.NoError(t, err, "listen :0 failed")
	defer func() {
		err := ln.Close()
		require.NoError(t, err)
	}()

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
		require.FailNow(t, "Start() did not return on port-in-use scenario")
	}

	logs := buf.String()
	assert.Contains(t, logs, "Starting server")
	assert.Contains(t, logs, "Server error")

	s.Shutdown(100 * time.Millisecond)
}
