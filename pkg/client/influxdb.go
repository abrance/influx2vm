package client

import (
	"context"
	"fmt"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"

	"jiawei/influx2vm/pkg/models"
)

// InfluxDBClientInterface defines the interface for InfluxDB operations
type InfluxDBClientInterface interface {
	WriteMetric(ctx context.Context, metric *models.Metric) error
	WriteMetrics(ctx context.Context, metrics []*models.Metric) error
	Query(ctx context.Context, query string) (*models.QueryResult, error)
	Close()
}

// InfluxDBClient wraps the influxdb2 client
type InfluxDBClient struct {
	client     influxdb2.Client
	writeAPI   api.WriteAPI
	queryAPI   api.QueryAPI
	org        string
	bucket     string
	token      string
	url        string
}

// NewInfluxDBClient creates a new InfluxDB client
func NewInfluxDBClient(url, token, org, bucket string) *InfluxDBClient {
	client := influxdb2.NewClient(url, token)
	writeAPI := client.WriteAPI(org, bucket)
	queryAPI := client.QueryAPI(org)

	return &InfluxDBClient{
		client:   client,
		writeAPI: writeAPI,
		queryAPI: queryAPI,
		org:      org,
		bucket:   bucket,
		token:    token,
		url:      url,
	}
}

// WriteMetric writes a single metric to InfluxDB
func (c *InfluxDBClient) WriteMetric(ctx context.Context, metric *models.Metric) error {
	if metric == nil {
		return fmt.Errorf("metric cannot be nil")
	}

	point := influxdb2.NewPoint(
		metric.Measurement,
		metric.Tags,
		metric.Fields,
		metric.Timestamp,
	)

	c.writeAPI.WritePoint(point)
	return nil
}

// WriteMetrics writes multiple metrics to InfluxDB
func (c *InfluxDBClient) WriteMetrics(ctx context.Context, metrics []*models.Metric) error {
	if metrics == nil {
		return fmt.Errorf("metrics cannot be nil")
	}

	for _, metric := range metrics {
		err := c.WriteMetric(ctx, metric)
		if err != nil {
			return err
		}
	}

	// Flush writes
	c.writeAPI.Flush()

	return nil
}

// Query executes a query against InfluxDB
func (c *InfluxDBClient) Query(ctx context.Context, query string) (*models.QueryResult, error) {
	result, err := c.queryAPI.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	// Convert to our model
	queryResult := &models.QueryResult{}
	
	// Process results
	items := make([]models.QueryResultItem, 0)
	item := models.QueryResultItem{
		StatementID: 0,
		Series:      make([]models.QueryResultSeries, 0),
	}
	
	// Simple processing - just collect basic info
	for result.Next() {
		// In a real implementation, you would parse the actual results
		// For now, we'll just create a minimal structure
	}

	// Check for an error
	if result.Err() != nil {
		return nil, fmt.Errorf("query iteration error: %w", result.Err())
	}

	items = append(items, item)
	queryResult.Results = items

	return queryResult, nil
}

// Close closes the InfluxDB client
func (c *InfluxDBClient) Close() {
	c.client.Close()
}