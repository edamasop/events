package events

import "time"

const (
	ShipmentCreated EventType = "shipment.created"
	ShipmentUpdated EventType = "shipment.updated"
	ShipmentDeleted EventType = "shipment.deleted"
)

// ShipmentPayload is the message body published by shipment-service.
type ShipmentPayload struct {
	ID             int64      `json:"id"`
	OrderID        int64      `json:"order_id"`
	CustomerID     int64      `json:"customer_id"`
	Status         string     `json:"status"`
	ShippedAt      *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	Carrier        *string    `json:"carrier,omitempty"`
	TrackingNumber *string    `json:"tracking_number,omitempty"`
}
