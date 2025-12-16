# Hetzner Robot SDK (Go)

A provider-agnostic Go SDK for the Hetzner Robot API. The SDK wraps the
[`github.com/syself/hrobot-go`](https://github.com/syself/hrobot-go) client for
standard endpoints and implements missing functionality with a lightweight
HTTP client.

## Features

- Basic auth against `https://robot-ws.your-server.de`
- Typed wrapper exposing both the upstream `hrobot` client and custom endpoints
- Resilient HTTP client with JSON handling, timeout, and retries for 429/5xx
- Strongly typed request/response structures

## Installation

```bash
go get hetzner-robot-sdk
```

## Usage

```go
package main

import (
    "context"
    "log"

    robotsdk "hetzner-robot-sdk/client"
)

func main() {
    wrapper := robotsdk.NewWrapper("https://robot-ws.your-server.de", "username", "password")

    srv, err := wrapper.GetServer(context.Background(), 12345)
    if err != nil {
        log.Fatalf("get server: %v", err)
    }
    log.Printf("Server: %+v", srv)

    if err := wrapper.EnableRescue(12345, "linux", []string{"ssh-rsa AAA..."}); err != nil {
        log.Fatalf("enable rescue: %v", err)
    }
}
```

## Testing

Tests use `httptest.Server` to validate endpoints and payloads:

```bash
go test ./...
```

## License

MIT
