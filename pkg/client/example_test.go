package client_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"jiawei/influx2vm/pkg/client"
	"jiawei/influx2vm/pkg/models"
)

// Example of using the real InfluxDB client
func ExampleInfluxDBClient() {
	// Note: This example assumes you have InfluxDB running
	// In practice, you would use environment variables or config
	url := "http://localhost:8086"
	token := "your-token-here"
	org := "myorg"
	bucket := "mybucket"

	// Create client
	influxClient := client.NewInfluxDBClient(url, token, org, bucket)
	defer influxClient.Close()

	// Create a metric
	metric := &models.Metric{
		Measurement: "cpu",
		Tags: map[string]string{
			"host": "server01",
			"region": "us-west",
		},
		Fields: map[string]interface{}{
			"usage": 65.5,
			"temperature": 62.3,
		},
		Timestamp: time.Now(),
	}

	// Write the metric
	ctx := context.Background()
	err := influxClient.WriteMetric(ctx, metric)
	if err != nil {
		fmt.Printf("Error writing metric: %v\n", err)
		return
	}

	fmt.Println("Metric written successfully")
	// Output: Metric written successfully
}

// Example of using the mock client in tests
func TestInfluxDBClient_WriteMetric(t *testing.T) {
	// Create mock client
	mockClient := client.NewMockInfluxDBClient()

	// Create a metric
	metric := &models.Metric{
		Measurement: "cpu",
		Tags: map[string]string{
			"host": "server01",
			"region": "us-west",
		},
		Fields: map[string]interface{}{
			"usage": 65.5,
			"temperature": 62.3,
		},
		Timestamp: time.Now(),
	}

	// Write the metric
	ctx := context.Background()
	err := mockClient.WriteMetric(ctx, metric)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify the metric was stored
	metrics := mockClient.GetMetrics()
	if len(metrics) != 1 {
		t.Fatalf("Expected 1 metric, got %d", len(metrics))
	}

	if metrics[0].Measurement != "cpu" {
		t.Errorf("Expected measurement 'cpu', got '%s'", metrics[0].Measurement)
	}
}

// Example of testing error handling with mock
func TestInfluxDBClient_WriteMetric_Error(t *testing.T) {
	// Create mock client
	mockClient := client.NewMockInfluxDBClient()

	// Set up error
	expectedError := fmt.Errorf("simulated write error")
	mockClient.SetWriteError(expectedError)

	// Try to write a metric
	ctx := context.Background()
	err := mockClient.WriteMetric(ctx, &models.Metric{
		Measurement: "test",
		Timestamp: time.Now(),
	})

	// Verify error was returned
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if err.Error() != expectedError.Error() {
		t.Errorf("Expected error '%v', got '%v'", expectedError, err)
	}
}

// Example of using mock for query testing
func TestInfluxDBClient_Query(t *testing.T) {
	// Create mock client
	mockClient := client.NewMockInfluxDBClient()

	// Set up a mock query result
	expectedResult := &models.QueryResult{
		Results: []models.QueryResultItem{
			{
				StatementID: 0,
				Series: []models.QueryResultSeries{
					{
						Name: "cpu",
						Columns: []string{"time", "host", "usage"},
						Values: [][]interface{}{
							{time.Now(), "server01", 65.5},
						},
					},
				},
			},
		},
	}

	// Set the result for a specific query
	query := "from(bucket:\"mybucket\") |> range(start: -1h) |> filter(fn: (r) => r._measurement == \"cpu\")"
	mockClient.SetQueryResult(query, expectedResult)

	// Execute the query
	ctx := context.Background()
	result, err := mockClient.Query(ctx, query)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify the result
	if len(result.Results) != 1 {
		t.Fatalf("Expected 1 result item, got %d", len(result.Results))
	}

	if len(result.Results[0].Series) != 1 {
		t.Fatalf("Expected 1 series, got %d", len(result.Results[0].Series))
	}

	if result.Results[0].Series[0].Name != "cpu" {
		t.Errorf("Expected series name 'cpu', got '%s'", result.Results[0].Series[0].Name)
	}
}