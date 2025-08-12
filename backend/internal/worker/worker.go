package worker

import (
	"log/slog"
	"rinha/internal/database"
	"rinha/internal/pay"
	"rinha/internal/payment"
	"rinha/internal/vars"
	"strconv"
	"time"
)

var CreatePaymentCh = make(chan *payment.Payment)

func RunRoutines() {
	go enqueueRoutine()
	for i := range vars.WorkerCount {
		slog.Info("[WRK-" + strconv.Itoa(i+1) + "] Starting dequeue with routine")
		go dequeueRoutine()
	}
}

func enqueueRoutine() {
	slog.Info("Worker started")
	for p := range CreatePaymentCh {
		if p == nil {
			continue
		}

		err := database.Enqueue(p)
		if err != nil {
			slog.Error("Failed to enqueue payment", "correlationId", p.CorrelationID, "amount", p.Amount, "error", err)
			continue
		}
	}
}

func dequeueRoutine() {
	for {
		time.Sleep(50 * time.Millisecond)
		p, raw := database.Dequeue()

		if p == nil {
			continue
		}
		err := pay.Pay(p)
		if err != nil {
			database.Nack(raw)
		} else {
			database.Insert(p)
		}
	}
}
