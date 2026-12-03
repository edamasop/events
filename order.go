package events

import (
	"github.com/shopspring/decimal"
)

const (
	OrderCreated EventType = "order.created"
	OrderUpdated EventType = "order.updated"
	OrderDeleted EventType = "order.deleted"

	OrderPending       EventType = "order.pending"
	OrderPaid          EventType = "order.paid"
	OrderCancelled     EventType = "order.cancelled"
	OrderPaymentFailed EventType = "order.payment_failed"
	OrderCompleted     EventType = "order.completed"
)

type OrderPayload struct {
	ID          int64           `json:"id"`
	OrderNumber string          `json:"order_number"`
	CustomerID  int64           `json:"customer_id"`
	Status      string          `json:"status"`
	TotalAmount decimal.Decimal `json:"total_amount"`
	Currency    string          `json:"currency"`
}
