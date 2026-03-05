# sse-go

`sse-go` is a small Go application that demonstrates real-time updates with Server-Sent Events (SSE). It serves a simple web UI and streams simulated stock price updates to connected clients.

## Features

- SSE endpoint at `/events`
- Embedded web page at `/` using `EventSource`
- In-memory stock price simulator for `AAPL`, `GOOGL`, and `MSFT`
- Non-blocking publish model for slow SSE subscribers
- Graceful shutdown on `Ctrl+C`

## Requirements

- Go 1.25+

## Run Locally

```bash
go run ./cmd/sse-server
```

The server starts on `http://localhost:8080` by default.

Open `http://localhost:8080` in your browser to view live stock updates.

## Configuration

Environment variables:

- `PORT` -> HTTP port to listen on (default: `8080`)

Example:

```bash
PORT=9090 go run ./cmd/sse-server
```

## Endpoints

- `GET /` -> serves the embedded HTML UI
- `GET /events` -> SSE stream of stock updates

## SSE Event Format

Event name:

```text
stock-update
```

Event payload:

```json
{
  "symbol": "AAPL",
  "price": 151.23
}
```

Quick stream check from terminal:

```bash
curl -N http://localhost:8080/events
```

## Project Structure

```text
cmd/sse-server/main.go         # application entrypoint
internal/config/               # environment-based config
internal/market/               # stock symbols and quote simulator
internal/sse/                  # SSE event model, hub, and handler
internal/web/                  # embedded HTML UI and web handler
```

## How It Works

1. A market simulator emits random price changes at a fixed interval.
2. Each quote is converted into an SSE event (`stock-update`).
3. The SSE hub fans out events to all connected `/events` clients.
4. The browser UI listens with `EventSource` and updates prices in real time.

