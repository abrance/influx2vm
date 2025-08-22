# InfluxDB Client Package

This package provides a client for interacting with InfluxDB 2.x, along with mock implementations for testing.

## Structure

- `client/` - Contains the InfluxDB client implementation and mock
- `models/` - Contains data models for metrics and query results
- `client/example_test.go` - Examples and tests for the client

## Installation

```bash
go mod tidy
```

## Usage

### Real Client

```go
import (
    "context"
    "time"
    
    "jiawei/influx2vm/pkg/client"
    "jiawei/influx2vm/pkg/models"
)

// Create client
client := client.NewInfluxDBClient("http://localhost:8086", "your-token", "org", "bucket")
defer client.Close()

// Create a metric
metric := &models.Metric{
    Measurement: "cpu",
    Tags: map[string]string{
        "host": "server01",
    },
    Fields: map[string]interface{}{
        "usage": 65.5,
    },
    Timestamp: time.Now(),
}

// Write the metric
ctx := context.Background()
err := client.WriteMetric(ctx, metric)
```

### Mock Client (for testing)

```go
import (
    "jiawei/influx2vm/pkg/client"
    "jiawei/influx2vm/pkg/models"
)

// Create mock client
mockClient := client.NewMockInfluxDBClient()

// Use it in your tests
err := mockClient.WriteMetric(ctx, metric)
// ... test your code

// Verify interactions
metrics := mockClient.GetMetrics()
assert.Equal(t, 1, len(metrics))
```

## Running Tests

```bash
go test -v ./pkg/...
```

## Examples

See `examples/influxdb_example.go` for a complete example of how to use the client.