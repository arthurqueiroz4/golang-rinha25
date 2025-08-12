package main

import (
	"log"
	"log/slog"
	"os"
	"rinha/api"
	"rinha/internal/database"
	"rinha/internal/vars"
	"rinha/internal/worker"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// app := fiber.New(fiber.Config{
	// 	Prefork:               true,
	// 	CaseSensitive:         true,
	// 	StrictRouting:         true,
	// 	DisableStartupMessage: true,
	// 	ServerHeader:          "Fiber",
	// 	ReadBufferSize:        4096,
	// 	WriteBufferSize:       4096,
	// 	Concurrency:           256 * 1024,
	// 	JSONEncoder:           json.Marshal,
	// 	JSONDecoder:           json.Unmarshal,
	// })
	app := fiber.New()
	api.Register(app)
	app.Use(logger.New())

	vars.DefaultPaymentProcessorURL = os.Getenv("DEFAULT_PAYMENT_PROCESSOR_URL")
	vars.FallbackPaymentProcessorURL = os.Getenv("FALLBACK_PAYMENT_PROCESSOR_URL")
	slog.Info("Default payment processor URL", "url", vars.DefaultPaymentProcessorURL)
	slog.Info("Fallback payment processor URL", "url", vars.FallbackPaymentProcessorURL)

	vars.ConnectionStringPostgres = os.Getenv("CONNECTION_STRING_POSTGRES")
	if vars.ConnectionStringPostgres == "" {
		panic("CONNECTION_STRING_POSTGRES environment variable is required")
	}

	vars.ConnectionStringRedis = os.Getenv("CONNECTION_STRING_REDIS")
	if vars.ConnectionStringRedis == "" {
		panic("CONNECTION_STRING_REDIS environment variable is required")
	}

	vars.WorkerCount, _ = strconv.Atoi(os.Getenv("WORKER_COUNT"))
	if vars.WorkerCount == 0 {
		vars.WorkerCount = 5
	}

	database.Connect()
	defer database.Close()

	go worker.RunRoutines()

	slog.Info("Starting server on :8080")
	log.Fatalln(app.Listen(":8080"))
}
