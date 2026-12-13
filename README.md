# learn-go

Hands-on Go experiments focused on **network automation** against a Cisco IOS-XE Catalyst 8000v (DevNet Always-On Sandbox), using [scrapligo](https://github.com/scrapli/scrapligo).

## Structure

```text
.
├── cmd/
│   ├── http-ping/           # Minimal Go HTTP server (/ and /ping)
│   ├── cli-interfaces/      # SSH CLI query (show ip interface brief) via scrapligo/platform
│   └── netconf-interfaces/  # NETCONF + YANG (ietf-interfaces) decoded into Go structs
├── internal/
│   ├── config/              # Shared environment variable loader
│   └── yang/                # ietf-interfaces NETCONF XML decoder + unit tests
├── .env.example
└── go.mod
```

## Setup

Copy `.env.example` to `.env` and fill in your DevNet sandbox credentials (`.env` is gitignored):

```bash
cp .env.example .env
set -a && source .env && set +a
```

## Run & Test

```bash
# Run offline unit tests
go test -v ./...

# 1. SSH CLI (scrapligo platform driver)
go run ./cmd/cli-interfaces

# 2. Model-driven NETCONF / YANG (encoding/xml -> Go structs)
go run ./cmd/netconf-interfaces

# 3. Minimal HTTP ping server
go run ./cmd/http-ping
```
