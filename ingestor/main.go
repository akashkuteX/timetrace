package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type Span struct {
	TraceID     string            `json:"trace_id"`
	SpanID      string            `json:"span_id"`
	ServiceName string            `json:"service_name"`
	Operation   string            `json:"operation"`
	StartTime   time.Time         `json:"start_time"`
	DurationMs  int64             `json:"duration_ms"`
	Status      string            `json:"status"`
	Attributes  map[string]string `json:"attributes"`
}

func main() {
	ctx := context.Background()

	// --- Connect to ClickHouse ---
	ch, err := clickhouse.Open(&clickhouse.Options{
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
	defer ch.Close()
	fmt.Println("Connected to ClickHouse")

	// --- Create traces table if not exists ---
	err = ch.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS traces (
			trace_id     String,
			span_id      String,
			service_name String,
			operation    String,
			start_time   DateTime,
			duration_ms  Int64,
			status       String,
			attributes   String
		) ENGINE = MergeTree()
		ORDER BY (start_time, trace_id)
	`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	fmt.Println("Traces table ready")

	// --- Connect to Redis ---
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Redis connect error: %v", err)
	}
	fmt.Println("Connected to Redis")

	// --- Connect to Kafka consumer ---
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"localhost:9092"},
		Topic:    "spans",
		GroupID:  "timetrace-ingestor",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})
	defer reader.Close()
	fmt.Println("Listening for spans on Kafka topic: spans")

	// --- Main loop: read from Kafka, write to ClickHouse + Redis ---
	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Kafka read error: %v", err)
			continue
		}

		var span Span
		if err := json.Unmarshal(msg.Value, &span); err != nil {
			log.Printf("Failed to parse span: %v", err)
			continue
		}

		// Write to ClickHouse
		attrsJSON, _ := json.Marshal(span.Attributes)
		err = ch.Exec(ctx, `
			INSERT INTO traces 
			(trace_id, span_id, service_name, operation, start_time, duration_ms, status, attributes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			span.TraceID,
			span.SpanID,
			span.ServiceName,
			span.Operation,
			span.StartTime,
			span.DurationMs,
			span.Status,
			string(attrsJSON),
		)
		if err != nil {
			log.Printf("ClickHouse insert error: %v", err)
			continue
		}

		// Cache in Redis (expire after 10 minutes)
		rdb.Set(ctx, "span:"+span.SpanID, string(msg.Value), 10*time.Minute)

		fmt.Printf("Ingested span: %s | service: %s | status: %s\n",
			span.SpanID, span.ServiceName, span.Status)
	}
}