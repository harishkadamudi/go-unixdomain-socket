package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClientPingAndTime(t *testing.T) {
	sock := filepath.Join(os.TempDir(), fmt.Sprintf("unix_ipc_client_test_%d.sock", time.Now().UnixNano()))

	// ensure cleanup
	defer func() { _ = os.Remove(sock) }()

	// create a local HTTP server that listens on the unix socket
	if err := os.RemoveAll(sock); err != nil {
		t.Fatalf("remove stale socket: %v", err)
	}
	lis, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix socket: %v", err)
	}
	defer lis.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "pong")
	})
	mux.HandleFunc("/time", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "server time: %s\n", time.Now().Format(time.RFC3339Nano))
	})

	srv := &http.Server{Handler: mux}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(lis) }()

	// give server a moment to start
	time.Sleep(50 * time.Millisecond)

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return net.Dial("unix", sock)
		},
	}
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second}

	// /ping
	resp, err := client.Get("http://unix/ping")
	if err != nil {
		t.Fatalf("ping request failed: %v", err)
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("reading ping body failed: %v", err)
	}
	if strings.TrimSpace(string(b)) != "pong" {
		t.Fatalf("unexpected ping response: %q", string(b))
	}

	// /time
	resp, err = client.Get("http://unix/time")
	if err != nil {
		t.Fatalf("time request failed: %v", err)
	}
	b, err = io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("reading time body failed: %v", err)
	}
	s := strings.TrimSpace(string(b))
	if !strings.HasPrefix(s, "server time: ") {
		t.Fatalf("unexpected time response: %q", s)
	}

	// shutdown server
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)

	select {
	case err := <-done:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("server exited with error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}
