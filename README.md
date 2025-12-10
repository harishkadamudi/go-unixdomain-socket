# unix-ipc-demo

A minimal HTTP server that listens on a Unix domain socket and exposes simple endpoints for demos and testing.

**Repository layout**
- `cmd/server/main.go`: Server implementation that listens on a Unix socket at `/sockets/unix_ipc_demo.sock` when running in the container.

**What it does**
- Listens on a Unix domain socket (`/sockets/unix_ipc_demo.sock`) inside the container.
- Exposes two HTTP endpoints:
  - `GET /ping` — returns `pong`.
  - `GET /time` — returns the server time.
- Handles `SIGINT`/`SIGTERM` to cleanly shut down and remove the socket file.

**Quickstart (macOS / Linux)**

1. Build or run directly with `go` (from project root):

```zsh
# Run directly
go run ./cmd/server

# Or build then run
go build -o bin/server ./cmd/server
./bin/server
```

2. In another terminal, query the endpoints using `curl`'s Unix-socket support:

```zsh
# Ping endpoint (when running server locally)
curl --unix-socket /sockets/unix_ipc_demo.sock http://localhost/ping

# Time endpoint (when running server locally)
curl --unix-socket /sockets/unix_ipc_demo.sock http://localhost/time
```

Notes:
- The server removes any stale socket at startup, so you normally don't need to clean it up manually.
- If you stop the server it will remove the socket file as part of shutdown.

**Docker / Compose**

This repository includes a `docker-compose.yml` that builds the server and a custom nginx image which proxies HTTP requests to the Go server over a shared Unix domain socket (mounted at `/sockets`).

To start the stack:

```zsh
docker compose up --build -d
```

Compose build-time args and environment
- `SOCKET_GID` (default `1000`): the GID that will own the Unix socket inside the server image. The nginx image is built so its `nginx` user is a member of this group. You can override it when running Compose, for example:

```zsh
SOCKET_GID=2000 docker compose up --build -d
```

- `NGINX_UID` (default `101`): UID used when recreating the `nginx` user inside the custom nginx image. Override with:

```zsh
NGINX_UID=1500 SOCKET_GID=2000 docker compose up --build -d
```

**Troubleshooting**
- If nginx returns `502 Bad Gateway`, check the socket exists in both containers and has matching group ownership and permissions:

```zsh
docker exec unix_ipc_demo_server ls -l /sockets
docker exec unix_ipc_demo_nginx ls -l /sockets
```

**Graceful shutdown**
- The server listens for `SIGINT`/`SIGTERM`, triggers `server.Close()` and closes the listener, then removes the socket file.

**Extending / Testing**
- Add more HTTP handlers to `cmd/server/main.go`.
- Consider adding tests that dial the Unix socket and exercise endpoints.

If you'd like, I can:
- Add a small client example program that connects to the Unix socket.
- Add a unit test that starts the server on a temporary socket and verifies endpoints.

WordPress post & diagram
------------------------
There is a ready-to-paste WordPress HTML post in `docs/post-wordpress.html` that explains the example, how to run it, debugging steps, and best practices. A sequence diagram is available at `docker/sequence-diagram.svg`.

You can paste the contents of `docs/post-wordpress.html` into your WordPress editor (HTML mode) to create a post targeted at developers.
# unix-ipc-demo

A minimal HTTP server that listens on a Unix domain socket and exposes simple endpoints for demos and testing.

**Repository layout**
- `cmd/server/main.go`: Server implementation that listens on a Unix socket at `/tmp/unix_ipc_demo.sock`.

**What it does**
- Listens on a Unix domain socket (`/tmp/unix_ipc_demo.sock`).
- Exposes two HTTP endpoints:
  - `GET /ping` — returns `pong`.
  - `GET /time` — returns the server time.
- Handles `SIGINT`/`SIGTERM` to cleanly shut down and remove the socket file.

**Quickstart (macOS / Linux)**

1. Build or run directly with `go` (from project root):

```zsh
# Run directly
go run ./cmd/server

# Or build then run
go build -o bin/server ./cmd/server
./bin/server
```

2. In another terminal, query the endpoints using `curl`'s Unix-socket support:

```zsh
# Ping endpoint
curl --unix-socket /tmp/unix_ipc_demo.sock http://localhost/ping

# Time endpoint
curl --unix-socket /tmp/unix_ipc_demo.sock http://localhost/time
```

Notes:
- The server removes any stale socket at startup, so you normally don't need to clean it up manually.
- If you stop the server it will remove the socket file as part of shutdown.

**Socket path**
- Socket file: `/tmp/unix_ipc_demo.sock` (hard-coded in `cmd/server/main.go` via the `socketPath` constant).

**Troubleshooting**
- Permission errors when binding or connecting:
  - Check socket existence and permissions: `ls -l /tmp/unix_ipc_demo.sock`.
  - Remove stale socket and retry: `rm -f /tmp/unix_ipc_demo.sock`.
- If `curl --unix-socket` is not available, install a modern `curl` or use `socat`/`nc` to exercise the socket.

**Graceful shutdown**
- The server listens for `SIGINT`/`SIGTERM`, triggers `server.Close()` and closes the listener, then removes the socket file.

**Extending / Testing**
- Add more HTTP handlers to `cmd/server/main.go`.
- Consider adding tests that dial the Unix socket and exercise endpoints.

If you'd like, I can also:
- Add a small client example program that connects to the Unix socket.
- Add a unit test that starts the server on a temporary socket and verifies endpoints.
