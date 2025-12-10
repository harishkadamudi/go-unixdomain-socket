package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// const socketPath = "/tmp/unix_ipc_demo.sock"

//const socketPath = "/sockets/unix_ipc_demo.sock"

const socketDir = "/sockets"
const socketPath = socketDir + "/unix_ipc_demo.sock"

func main() {
	server, lis, err := createServer(socketPath)
	if err != nil {
		log.Fatalf("failed to setup server: %v", err)
	}
	log.Printf("Server listening on unix socket: %s\n", socketPath)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-stop
		log.Println("Shutting down server...")
		// Close listener & cleanup socket file
		_ = server.Close()
		_ = lis.Close()
		_ = os.Remove(socketPath)

		log.Println("Server shutdown complete")
		os.Exit(0)
	}()

	// Start HTTP server over the Unix listener
	if err := server.Serve(lis); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server error: %v", err)
	}
}

// createServer constructs the HTTP server and Unix listener for the given socket path.
// It removes any stale socket file, creates the listener and registers handlers.
func createServer(socketPath string) (*http.Server, net.Listener, error) {

	// Ensure directory exists
	if err := os.MkdirAll(socketDir, 0777); err != nil {
		log.Fatalf("failed to create socket dir: %v", err)
	}

	// Remove if any stale socket connection exists
	if err := os.RemoveAll(socketPath); err != nil {
		return nil, nil, fmt.Errorf("failed to remove existing socket: %w", err)
	}

	// create the unix domain socket listener
	lis, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to listen on unix socket %s: %w", socketPath, err)
	}

	// Determine desired socket gid from env var (default 1000) and set permissions to 0660
	gid := 1000
	if g := os.Getenv("SOCKET_GID"); g != "" {
		if gi, err := strconv.Atoi(g); err == nil {
			gid = gi
		}
	}

	// Attempt to change ownership to root:gid and set permissions to 0660 so a group member
	// (for example nginx running in another container) can connect without world-writable socket.
	if err := os.Chown(socketPath, 0, gid); err != nil {
		log.Printf("warning: failed to chown socket %s to gid %d: %v", socketPath, gid, err)
	}
	if err := os.Chmod(socketPath, 0660); err != nil {
		log.Printf("warning: failed to chmod socket %s: %v", socketPath, err)
	}

	// HTTP handler setup
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		log.Println("received /ping request")
		// Simple text response
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "pong")
	})

	mux.HandleFunc("/time", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now().Format(time.RFC3339Nano)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "server time: %s\n", now)
	})

	server := &http.Server{
		Handler: mux,
	}

	return server, lis, nil
}
