package pay

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"rinha/internal/payment"
	"rinha/internal/vars"
	"strconv"
	"time"
)

var client = &http.Client{}

func Pay(p *payment.Payment) error {
	ext := &payment.ExternalPayment{
		CorrelationID: p.CorrelationID,
		Amount:        p.Amount,
		RequestedAt:   p.RequestedAt.UTC().Format(time.RFC3339Nano),
	}
	ptype := getBestPaymentProcessor()
	err := doRequestToCreateExternalPayment(ext, ptype)
	if err != nil {
		slog.Error("Failed to process payment", "payment", p, "error", err)
		return err
	}

	// slog.Info("Payment processed", "correlationId", p.CorrelationID, "amount", p.Amount, "type", p.Type)
	p.Type = ptype
	return nil
}

func doRequestToCreateExternalPayment(e *payment.ExternalPayment, ptype payment.ProcessorType) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}
	rdr := bytes.NewReader(payload)
	var req *http.Request
	if ptype == payment.Default {
		req, err = http.NewRequest(http.MethodPost, vars.DefaultPaymentProcessorURL+vars.CreatePaymentEndpoint, rdr)
	} else {
		req, err = http.NewRequest(http.MethodPost, vars.FallbackPaymentProcessorURL+vars.CreatePaymentEndpoint, rdr)
	}
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		bodyString := string(bodyBytes)
		fmt.Printf("Payment processor response (status %d): %s\n", resp.StatusCode, bodyString)
		return errors.New("failed to process payment, status code: " + resp.Status)
	}

	return nil
}

func getBestPaymentProcessor() payment.ProcessorType {
	val, err := vars.Redis.Get(vars.Ctx, "best_processor").Result()
	if err != nil {
		slog.Error("Failed to read best processor from Redis", "error", err)
		return payment.Default
	}

	i, err := strconv.Atoi(val)
	if err != nil {
		slog.Error("Invalid processor type in Redis", "value", val)
		return payment.Default
	}

	return payment.ProcessorType(i)
}
