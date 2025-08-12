package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"rinha/internal/payment"
	"rinha/internal/vars"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	ctx = context.Background()
	pch = make(chan *payment.Payment)
)

// func Enqueue(p *payment.Payment) error {
// 	pch <- p
// 	return nil
// }
//
// func Dequeue() *payment.Payment {
// 	return <-pch
// }

func Enqueue(p *payment.Payment) error {
	// slog.Info("redis#Enqueue", "correlationId", p.CorrelationID, "amount", p.Amount)
	payload, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("failed to marshal payment: %w", err)
	}

	err = vars.Redis.LPush(ctx, "payment_queue", payload).Err()
	return err
}

func Dequeue() (*payment.Payment, string) {
	val, err := vars.Redis.RPop(ctx, "payment_queue").Result()
	if err == redis.Nil {
		return nil, ""
	}
	if err != nil {
		slog.Error("failed to dequeue", "err", err)
		return nil, ""
	}

	var p payment.Payment
	if err := json.Unmarshal([]byte(val), &p); err != nil {
		slog.Error("failed to unmarshal payment", "err", err)
		// vars.Redis.LRem(ctx, "processing_queue", 1, val)
		return nil, ""
	}

	return &p, val
}

// func Ack(val string) {
// 	vars.Redis.LRem(ctx, "processing_queue", 1, val)
// }

func Nack(val string) {
	vars.Redis.LRem(ctx, "processing_queue", 1, val)
	vars.Redis.LPush(ctx, "payment_queue", val)
}

func Insert(p *payment.Payment) error {
	_, err := vars.Conn.Exec(ctx,
		`INSERT INTO payment (amount, correlation_id, requested_at, processor_type)
		VALUES ($1, $2, $3, $4)`,
		p.Amount, p.CorrelationID, p.RequestedAt, p.Type,
	)
	return err
}

const QuerySummary = `
	SELECT
			COALESCE(SUM(CASE WHEN processor_type = 0 THEN amount END), 0),
			COALESCE(COUNT(CASE WHEN processor_type = 0 THEN 1 END), 0),
			COALESCE(SUM(CASE WHEN processor_type = 1 THEN amount END), 0),
			COALESCE(COUNT(CASE WHEN processor_type = 1 THEN 1 END), 0)
		FROM payment
	`

func GetSummary(from, to time.Time, useFilter bool) (payment.Summary, error) {
	var ps payment.Summary

	if useFilter {
		vars.Conn.QueryRow(ctx,
			QuerySummary+"WHERE requested_at >= $1 AND requested_at < $2",
			from.UTC(), to.UTC()).Scan(
			&ps.Default.TotalAmount,
			&ps.Default.TotalRequests,
			&ps.Fallback.TotalAmount,
			&ps.Fallback.TotalRequests,
		)
		return ps, nil
	}

	vars.Conn.QueryRow(ctx, QuerySummary).
		Scan(
			&ps.Default.TotalAmount,
			&ps.Default.TotalRequests,
			&ps.Fallback.TotalAmount,
			&ps.Fallback.TotalRequests,
		)

	return ps, nil
}

// func GetSummary(from, to time.Time, useFilter bool) (payment.Summary, error) {
// 	var ps payment.Summary
//
// 	if useFilter {
// 		vars.Conn.QueryRow(ctx, `
// 		SELECT
// 			COALESCE(SUM(CASE WHEN processor_type = 0 THEN amount ELSE 0 END), 0) AS default_total_amount,
// 			COALESCE(COUNT(CASE WHEN processor_type = 0 THEN 1 END), 0) AS default_total_requests,
// 			COALESCE(SUM(CASE WHEN processor_type = 1 THEN amount ELSE 0 END), 0) AS fallback_total_amount,
// 			COALESCE(COUNT(CASE WHEN processor_type = 1 THEN 1 END), 0) AS fallback_total_requests
// 		FROM payment
// 		WHERE requested_at >= $1 AND requested_at < $2
// 	`, from.UTC(), to.UTC()).Scan(&ps.Default.TotalAmount, &ps.Default.TotalRequests, &ps.Fallback.TotalAmount, &ps.Fallback.TotalRequests)
// 		return ps, nil
// 	}
//
// 	vars.Conn.QueryRow(ctx, `
// 		SELECT
// 			COALESCE(SUM(CASE WHEN processor_type = 0 THEN amount ELSE 0 END), 0) AS default_total_amount,
// 			COALESCE(COUNT(CASE WHEN processor_type = 0 THEN 1 END), 0) AS default_total_requests,
// 			COALESCE(SUM(CASE WHEN processor_type = 1 THEN amount ELSE 0 END), 0) AS fallback_total_amount,
// 			COALESCE(COUNT(CASE WHEN processor_type = 1 THEN 1 END), 0) AS fallback_total_requests
// 		FROM payment
// 	`).Scan(&ps.Default.TotalAmount, &ps.Default.TotalRequests, &ps.Fallback.TotalAmount, &ps.Fallback.TotalRequests)
// 	return ps, nil
// }

func Connect() {
	config, err := pgxpool.ParseConfig(vars.ConnectionStringPostgres)
	if err != nil {
		panic(fmt.Errorf("unable to parse connection string: %v", err))
	}

	config.MaxConns = int32(vars.WorkerCount) * 1000
	config.MinConns = int32(vars.WorkerCount) / 1000
	config.MaxConnIdleTime = 60 * time.Second
	config.HealthCheckPeriod = 30 * time.Second

	ctx := vars.Ctx
	pool, err := pgxpool.NewWithConfig(vars.Ctx, config)
	if err != nil {
		panic(fmt.Errorf("unable to create pool: %v", err))
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		panic(fmt.Errorf("unable to ping database: %v", err))
	}

	slog.Info("Conected with database successfully")
	vars.Conn = pool

	opt, err := redis.ParseURL(vars.ConnectionStringRedis)
	if err != nil {
		log.Fatalf("Erro ao interpretar Redis URL: %v", err)
	}

	vars.Redis = redis.NewClient(opt)
}

func Close() {
	vars.Conn.Close()
}
