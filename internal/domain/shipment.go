package domain

import "time"

type ShipmentStatus string

const (
	StatusPending        ShipmentStatus = "pending"
	StatucPickedUp       ShipmentStatus = "picked_up"
	StatusInTransit      ShipmentStatus = "in_transit"
	StatusOutForDelivery ShipmentStatus = "out_for_delivery"
	StatusDelivered      ShipmentStatus = "delivered"
	StatusFailed         ShipmentStatus = "failed"
)

type Shipment struct {
	ID             int            `json:"id"`
	TrackingNumber string         `json:"tracking_number"`
	SenderName     string         `json:"sender_name"`
	SenderPhone    string         `json:"sender_phone"`
	ReceiverName   string         `json:"receiver_name"`
	ReceiverPhone  string         `json:"receiver_phone"`
	Origin         string         `json:"origin"`
	Destination    string         `json:"destination"`
	Description    string         `json:"description"`
	WeightKg       float64        `json:"weight_kg"`
	DriverID       *int           `json:"driver_id"`
	Status         ShipmentStatus `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      *time.Time     `json:"-"`
}
