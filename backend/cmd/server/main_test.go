package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want config
	}{
		{"defaults", map[string]string{}, config{Port: "8080", AllowedOrigin: "http://localhost:5173"}},
		{"overrides", map[string]string{"PORT": "9000", "CORS_ALLOWED_ORIGIN": "http://localhost:3000"},
			config{Port: "9000", AllowedOrigin: "http://localhost:3000"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := loadConfig(func(k string) string { return tc.env[k] })
			if got != tc.want {
				t.Fatalf("loadConfig() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestRunShutsDownGracefullyWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx, config{Port: "0", AllowedOrigin: "x"}, discardLogger()) }()

	time.Sleep(50 * time.Millisecond) // let the server start
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run() = %v, want nil after graceful shutdown", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("run() did not return after the context was cancelled")
	}
}

func TestRunReturnsErrorWhenPortIsTaken(t *testing.T) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, _ := net.SplitHostPort(ln.Addr().String())

	if err := run(context.Background(), config{Port: port, AllowedOrigin: "x"}, discardLogger()); err == nil {
		t.Fatal("run() = nil, want an error because the port is already in use")
	}
}
