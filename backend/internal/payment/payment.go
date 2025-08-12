package payment

import "time"

type ProcessorType int

const (
	Default ProcessorType = iota
	Fallback
)

type Payment struct {
	ID            int     `json:"-"`
	CorrelationID string  `json:"correlationId"`
	Amount        float64 `json:"amount"`
	Type          ProcessorType
	RequestedAt   time.Time
}

type (
	Summary struct {
		Default  SummaryDetails `json:"default"`
		Fallback SummaryDetails `json:"fallback"`
	}
	SummaryDetails struct {
		TotalAmount   float64 `json:"totalAmount"`
		TotalRequests int     `json:"totalRequests"`
	}
)

type ExternalPayment struct {
	CorrelationID string  `json:"correlationId"`
	Amount        float64 `json:"amount"`
	RequestedAt   string  `json:"requestedAt"`
}
