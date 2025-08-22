package models

import (
	"time"
)

// Metric represents a single metric data point
type Metric struct {
	Measurement string            `json:"measurement"`
	Tags        map[string]string `json:"tags"`
	Fields      map[string]interface{} `json:"fields"`
	Timestamp   time.Time         `json:"timestamp"`
}

// Query represents a query to InfluxDB
type Query struct {
	Command    string `json:"command"`
	Database   string `json:"database"`
	Precision  string `json:"precision"`
}

// QueryResult represents the result of a query
type QueryResult struct {
	Results []QueryResultItem `json:"results"`
}

// QueryResultItem represents a single result item
type QueryResultItem struct {
	StatementID int               `json:"statement_id"`
	Series      []QueryResultSeries `json:"series,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// QueryResultSeries represents a series in query result
type QueryResultSeries struct {
	Name    string                 `json:"name"`
	Tags    map[string]string      `json:"tags"`
	Columns []string               `json:"columns"`
	Values  [][]interface{}        `json:"values"`
}