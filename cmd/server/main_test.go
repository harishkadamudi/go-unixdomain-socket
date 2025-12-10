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

func TestPingAndTime(t *testing.T) {
	sock := filepath.Join(os.TempDir(), fmt.Sprintf("unix_ipc_demo_test_%d.sock", time.Now().UnixNano()))

	server, lis, err := createServer(sock)
	if err != nil {
		t.Fatalf("createServer error: %v", err)
	}
	defer func() {
		_ = server.Close()
		_ = lis.Close()
		_ = os.Remove(sock)
	}()

	done := make(chan error, 1)
	go func() {
		done <- server.Serve(lis)
	}()

	// Give the server a moment to start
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

	// graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)

	select {
	case err := <-done:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("server exited with error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}
