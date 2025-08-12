package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type healthCheckResult struct {
	Failing         bool  `json:"failing"`
	MinResponseTime int64 `json:"minResponseTime"`
}

type processorType int

const (
	Default processorType = iota
	Fallback
)

func (p processorType) String() string {
	return strconv.Itoa(int(p))
}

var (
	redisClient *redis.Client
	redisCtx    = context.Background()
)

const (
	healthCheckIntervalInSeconds = 5
	healthCheckEndpoint          = "/payments/service-health"
)

var (
	defaultPaymentProcessorURL  string = ""
	fallbackPaymentProcessorURL string = ""
)

func init() {
	defaultPaymentProcessorURL = os.Getenv("DEFAULT_PAYMENT_PROCESSOR_URL")
	fallbackPaymentProcessorURL = os.Getenv("FALLBACK_PAYMENT_PROCESSOR_URL")

	redisURL := os.Getenv("CONNECTION_STRING_REDIS")
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		panic("Failed to parse Redis URL: " + err.Error())
	}
	redisClient = redis.NewClient(opt)

	if err := redisClient.Ping(redisCtx).Err(); err != nil {
		panic("Failed to connect to Redis: " + err.Error())
	}
}

func main() {
	t := time.NewTicker(healthCheckIntervalInSeconds * time.Second)

	for range t.C {
		defaultCh := make(chan *healthCheckResult, 1)
		fallbackCh := make(chan *healthCheckResult, 1)

		go func() {
			defaultCh <- doRequest(defaultPaymentProcessorURL)
		}()

		go func() {
			fallbackCh <- doRequest(fallbackPaymentProcessorURL)
		}()

		defaultHealth := <-defaultCh
		fallbackHealth := <-fallbackCh

		if defaultHealth == nil && fallbackHealth == nil {
			continue
		}

		if defaultHealth != nil && defaultHealth.Failing {
			writeBestPaymentProcessor(Fallback)
			continue
		}

		if fallbackHealth != nil && fallbackHealth.Failing {
			writeBestPaymentProcessor(Default)
			continue
		}

		// TODO: Consider tax
		if defaultHealth != nil && fallbackHealth != nil {
			writeBestPaymentProcessor(Default)
		}
	}
}

func doRequest(url string) *healthCheckResult {
	resp, err := http.Get(url + healthCheckEndpoint)
	if err != nil {
		slog.Error("Failed to perform health check", "url", url, "error", err)
		return &healthCheckResult{Failing: true, MinResponseTime: 0}
	}

	b, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	if err != nil {
		slog.Error("Failed to read response body", "url", url, "error", err)
		return &healthCheckResult{Failing: true, MinResponseTime: 0}
	}
	h := new(healthCheckResult)
	err = json.Unmarshal(b, h)
	if err != nil {
		slog.Error("Failed to unmarshal health check response", "url", url, "error", err)
		return &healthCheckResult{Failing: true, MinResponseTime: 0}
	}

	return h
}

func writeBestPaymentProcessor(pt processorType) {
	err := redisClient.Set(redisCtx, "best_processor", pt.String(), 0).Err()
	if err != nil {
		slog.Error("Failed to write best payment processor to Redis", "error", err)
		return
	}
}
