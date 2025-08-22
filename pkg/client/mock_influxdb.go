package client

import (
	"context"
	"fmt"
	"sync"

	"jiawei/influx2vm/pkg/models"
)

// MockInfluxDBClient is a mock implementation of InfluxDBClientInterface
type MockInfluxDBClient struct {
	mu              sync.Mutex
	metrics         []*models.Metric
	buckets         map[string]bool
	queryResults    map[string]*models.QueryResult
	writeError      error
	queryError      error
	createBucketError error
	deleteBucketError error
}

// NewMockInfluxDBClient creates a new mock InfluxDB client
func NewMockInfluxDBClient() *MockInfluxDBClient {
	return &MockInfluxDBClient{
		metrics:      make([]*models.Metric, 0),
		buckets:      make(map[string]bool),
		queryResults: make(map[string]*models.QueryResult),
	}
}

// SetWriteError sets an error to be returned by WriteMetric and WriteMetrics
func (m *MockInfluxDBClient) SetWriteError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writeError = err
}

// SetQueryError sets an error to be returned by Query
func (m *MockInfluxDBClient) SetQueryError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.queryError = err
}

// SetCreateBucketError sets an error to be returned by CreateBucket
func (m *MockInfluxDBClient) SetCreateBucketError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createBucketError = err
}

// SetDeleteBucketError sets an error to be returned by DeleteBucket
func (m *MockInfluxDBClient) SetDeleteBucketError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleteBucketError = err
}

// SetQueryResult sets a result to be returned by Query for a specific query string
func (m *MockInfluxDBClient) SetQueryResult(query string, result *models.QueryResult) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.queryResults[query] = result
}

// GetMetrics returns all metrics that have been written
func (m *MockInfluxDBClient) GetMetrics() []*models.Metric {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.metrics
}

// GetBuckets returns all buckets that have been created
func (m *MockInfluxDBClient) GetBuckets() map[string]bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Return a copy to prevent external modification
	buckets := make(map[string]bool)
	for k, v := range m.buckets {
		buckets[k] = v
	}
	return buckets
}

// WriteMetric writes a single metric to the mock client
func (m *MockInfluxDBClient) WriteMetric(ctx context.Context, metric *models.Metric) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.writeError != nil {
		return m.writeError
	}

	if metric == nil {
		return fmt.Errorf("metric cannot be nil")
	}

	m.metrics = append(m.metrics, metric)
	return nil
}

// WriteMetrics writes multiple metrics to the mock client
func (m *MockInfluxDBClient) WriteMetrics(ctx context.Context, metrics []*models.Metric) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.writeError != nil {
		return m.writeError
	}

	if metrics == nil {
		return fmt.Errorf("metrics cannot be nil")
	}

	for _, metric := range metrics {
		if metric == nil {
			return fmt.Errorf("metric cannot be nil")
		}
		m.metrics = append(m.metrics, metric)
	}

	return nil
}

// Query returns a mock query result
func (m *MockInfluxDBClient) Query(ctx context.Context, query string) (*models.QueryResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.queryError != nil {
		return nil, m.queryError
	}

	if result, ok := m.queryResults[query]; ok {
		return result, nil
	}

	// Return a default empty result
	return &models.QueryResult{
		Results: []models.QueryResultItem{
			{
				StatementID: 0,
				Series:      []models.QueryResultSeries{},
			},
		},
	}, nil
}

// CreateBucket creates a mock bucket
func (m *MockInfluxDBClient) CreateBucket(ctx context.Context, bucketName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.createBucketError != nil {
		return m.createBucketError
	}

	m.buckets[bucketName] = true
	return nil
}

// DeleteBucket deletes a mock bucket
func (m *MockInfluxDBClient) DeleteBucket(ctx context.Context, bucketName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.deleteBucketError != nil {
		return m.deleteBucketError
	}

	if !m.buckets[bucketName] {
		return fmt.Errorf("bucket %s not found", bucketName)
	}

	delete(m.buckets, bucketName)
	return nil
}

// Close closes the mock client
func (m *MockInfluxDBClient) Close() {
	// Nothing to do for mock
}