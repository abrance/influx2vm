# Influx2VM

A tool for managing virtual machines with InfluxDB.

## Project Structure

```
.
├── cmd/
│   └── influx2vm/          # Main application
├── internal/               # Private application code
│   ├── api/                # API handlers
│   ├── config/             # Configuration
│   ├── service/            # Business logic
│   ├── store/              # Data storage
│   └── util/               # Utilities
├── pkg/                    # Public libraries
│   ├── client/             # Client libraries
│   └── models/             # Data models
├── configs/                # Configuration files
├── deployments/            # Deployment manifests
├── docs/                   # Documentation
├── scripts/                # Scripts
├── go.mod                  # Go module definition
└── go.sum                  # Go module checksums
```

## Getting Started

```bash
go run cmd/influx2vm/main.go
```

## Building

```bash
go build -o bin/influx2vm cmd/influx2vm/main.go
```