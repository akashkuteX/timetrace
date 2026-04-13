package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Span struct {
	TraceID     string    `json:"trace_id"`
	SpanID      string    `json:"span_id"`
	ServiceName string    `json:"service_name"`
	Operation   string    `json:"operation"`
	StartTime   time.Time `json:"start_time"`
	DurationMs  int64     `json:"duration_ms"`
	Status      string    `json:"status"`
	Attributes  string    `json:"attributes"`
}

var (
	ch  clickhouse.Conn
	rdb *redis.Client
)

func main() {
	ctx := context.Background()

	// --- Connect to ClickHouse ---
	var err error
	ch, err = clickhouse.Open(&clickhouse.Options{
		Addr: []string{"127.0.0.1:8123"},
		Auth: clickhouse.Auth{
			Database: "default",
			Username: "default",
			Password: "",
		},
		Protocol: clickhouse.HTTP,
	})
	if err != nil {
		log.Fatalf("ClickHouse connect error: %v", err)
	}
	fmt.Println("Connected to ClickHouse")

	// --- Connect to Redis ---
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Redis connect error: %v", err)
	}
	fmt.Println("Connected to Redis")

	// --- Setup Gin router ---
	r := gin.Default()
	r.Use(cors.Default())

	// Routes
	r.GET("/health", healthHandler)
	r.GET("/traces", getTracesHandler)
	r.GET("/traces/:trace_id", getTraceByIDHandler)
	r.GET("/traces/:trace_id/replay", replayTraceHandler)

	fmt.Println("API server running on http://localhost:3000")
	r.Run(":3000")
}

// GET /health
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GET /traces — list all traces
func getTracesHandler(c *gin.Context) {
	ctx := context.Background()

	rows, err := ch.Query(ctx, `
		SELECT trace_id, span_id, service_name, operation, start_time, duration_ms, status, attributes
		FROM traces
		ORDER BY start_time DESC
		LIMIT 100
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var spans []Span
	for rows.Next() {
		var s Span
		if err := rows.Scan(
			&s.TraceID, &s.SpanID, &s.ServiceName,
			&s.Operation, &s.StartTime, &s.DurationMs,
			&s.Status, &s.Attributes,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		spans = append(spans, s)
	}

	c.JSON(http.StatusOK, gin.H{"spans": spans, "count": len(spans)})
}

// GET /traces/:trace_id — get all spans for a trace
func getTraceByIDHandler(c *gin.Context) {
	ctx := context.Background()
	traceID := c.Param("trace_id")

	// Check Redis cache first
	cached, err := rdb.Get(ctx, "trace:"+traceID).Result()
	if err == nil {
		c.Data(http.StatusOK, "application/json", []byte(cached))
		return
	}

	// Fall back to ClickHouse
	rows, err := ch.Query(ctx, `
		SELECT trace_id, span_id, service_name, operation, start_time, duration_ms, status, attributes
		FROM traces
		WHERE trace_id = ?
		ORDER BY start_time ASC
	`, traceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var spans []Span
	for rows.Next() {
		var s Span
		if err := rows.Scan(
			&s.TraceID, &s.SpanID, &s.ServiceName,
			&s.Operation, &s.StartTime, &s.DurationMs,
			&s.Status, &s.Attributes,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		spans = append(spans, s)
	}

	if len(spans) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "trace not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"trace_id": traceID, "spans": spans})
}

// GET /traces/:trace_id/replay — replay a trace in order
func replayTraceHandler(c *gin.Context) {
	ctx := context.Background()
	traceID := c.Param("trace_id")

	rows, err := ch.Query(ctx, `
		SELECT trace_id, span_id, service_name, operation, start_time, duration_ms, status, attributes
		FROM traces
		WHERE trace_id = ?
		ORDER BY start_time ASC
	`, traceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var spans []Span
	for rows.Next() {
		var s Span
		if err := rows.Scan(
			&s.TraceID, &s.SpanID, &s.ServiceName,
			&s.Operation, &s.StartTime, &s.DurationMs,
			&s.Status, &s.Attributes,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		spans = append(spans, s)
	}

	if len(spans) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "trace not found"})
		return
	}

	// Build replay steps with relative timestamps
	type ReplayStep struct {
		Step        int    `json:"step"`
		SpanID      string `json:"span_id"`
		ServiceName string `json:"service_name"`
		Operation   string `json:"operation"`
		DurationMs  int64  `json:"duration_ms"`
		Status      string `json:"status"`
		OffsetMs    int64  `json:"offset_ms"`
	}

	var steps []ReplayStep
	baseTime := spans[0].StartTime
	for i, s := range spans {
		steps = append(steps, ReplayStep{
			Step:        i + 1,
			SpanID:      s.SpanID,
			ServiceName: s.ServiceName,
			Operation:   s.Operation,
			DurationMs:  s.DurationMs,
			Status:      s.Status,
			OffsetMs:    s.StartTime.Sub(baseTime).Milliseconds(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"trace_id": traceID,
		"steps":    steps,
		"total":    len(steps),
	})
}