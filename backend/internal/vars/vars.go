package vars

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	DefaultPaymentProcessorURL  string
	FallbackPaymentProcessorURL string
	BestPaymentProcessorFile    *os.File

	ConnectionStringPostgres string
	ConnectionStringRedis    string
	WorkerCount              int

	Ctx   context.Context = context.Background()
	Conn  *pgxpool.Pool
	Redis *redis.Client

	HealthCheckIntervalInSeconds = 5
	HealthCheckEndpoint          = "/payments/service-health"
	CreatePaymentEndpoint        = "/payments"
)
