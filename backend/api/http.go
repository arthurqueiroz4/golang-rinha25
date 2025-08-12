package api

import (
	"rinha/internal/database"
	"rinha/internal/payment"
	"rinha/internal/worker"
	"time"

	"github.com/araddon/dateparse"
	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App) {
	app.Post("/payments", PaymentController)
	app.Get("/payments-summary", PaymentSummaryController)
}

func PaymentController(ctx *fiber.Ctx) error {
	var p payment.Payment
	err := ctx.BodyParser(&p)
	if err != nil {
		return err
	}

	p.RequestedAt = time.Now()
	worker.CreatePaymentCh <- &p
	return nil
}

func PaymentSummaryController(ctx *fiber.Ctx) error {
	fromStr := ctx.Query("from")
	toStr := ctx.Query("to")

	from, _ := dateparse.ParseAny(fromStr)
	to, _ := dateparse.ParseAny(toStr)

	useFilter := !from.IsZero() || !to.IsZero()
	sums, _ := database.GetSummary(from, to, useFilter)

	return ctx.JSON(sums)
}
