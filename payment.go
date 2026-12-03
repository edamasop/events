package events

import "github.com/shopspring/decimal"

const (
	PaymentStatusSuccessful EventType = "payment.successful"
	PaymentStatusFailed     EventType = "payment.failed"
	PaymentStatusPending    EventType = "payment.pending"
	PaymentStatusCancelled  EventType = "payment.cancelled"
	PaymentStatusRefunded   EventType = "payment.refunded"
)

type PaymentPayload struct {
	ID          int64           `json:"id"`
	OrderID     int64           `json:"order_id"`
	CustomerID  int64           `json:"customer_id"`
	Status      string          `json:"status"`
	TotalAmount decimal.Decimal `json:"total_amount"`
	Currency    string          `json:"currency"`
}
