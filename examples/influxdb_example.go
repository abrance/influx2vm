package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"jiawei/influx2vm/pkg/client"
	"jiawei/influx2vm/pkg/models"
)

func main() {
	// This example shows how to use the InfluxDB client
	// Note: You need to have InfluxDB running for this to work
	fmt.Println("InfluxDB Client Example")

	// Example using mock client for testing
	exampleWithMock()
}

func exampleWithMock() {
	fmt.Println("\n=== Mock Client Example ===")

	// Create mock client
	mockClient := client.NewMockInfluxDBClient()

	// Create some metrics
	metrics := []*models.Metric{
		{
			Measurement: "cpu",
			Tags: map[string]string{
				"host":   "server01",
				"region": "us-west",
			},
			Fields: map[string]interface{}{
				"usage":       65.5,
				"temperature": 62.3,
			},
			Timestamp: time.Now(),
		},
		{
			Measurement: "memory",
			Tags: map[string]string{
				"host":   "server01",
				"region": "us-west",
			},
			Fields: map[string]interface{}{
				"used_percent": 72.1,
				"available":    2048,
			},
			Timestamp: time.Now(),
		},
	}

	// Write metrics
	ctx := context.Background()
	err := mockClient.WriteMetrics(ctx, metrics)
	if err != nil {
		log.Fatalf("Error writing metrics: %v", err)
	}

	fmt.Println("Metrics written successfully to mock client")

	// Retrieve metrics from mock
	storedMetrics := mockClient.GetMetrics()
	fmt.Printf("Stored %d metrics in mock client\n", len(storedMetrics))

	// Create a bucket
	err = mockClient.CreateBucket(ctx, "test-bucket")
	if err != nil {
		log.Fatalf("Error creating bucket: %v", err)
	}

	fmt.Println("Bucket 'test-bucket' created successfully")

	// Check buckets
	buckets := mockClient.GetBuckets()
	fmt.Printf("Buckets: %v\n", buckets)

	// Query example
	query := "from(bucket:\"test-bucket\") |> range(start: -1h)"
	result, err := mockClient.Query(ctx, query)
	if err != nil {
		log.Fatalf("Error querying: %v", err)
	}

	fmt.Printf("Query result: %+v\n", result)
}