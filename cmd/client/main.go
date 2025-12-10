package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"
)

const socketPath = "/tmp/unix_ipc_demo.sock"

func main() {
	// Custom transport that dials a Unix domain socket instead of TCP
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			// We ignore network & addr here; we always use our unix socket
			return net.Dial("unix", socketPath)
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}

	// 1) Call /ping
	if err := doRequest(client, "http://unix/ping"); err != nil {
		log.Fatalf("error calling /ping: %v", err)
	}

	// 2) Call /time
	if err := doRequest(client, "http://unix/time"); err != nil {
		log.Fatalf("error calling /time: %v", err)
	}
}

func doRequest(client *http.Client, url string) error {
	log.Printf("Requesting %s ...\n", url)

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}

	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Body:\n%s\n", string(body))
	fmt.Println("-----")

	return nil
}
