package domain

import "time"

type TrackingEvent struct {
	ID         int            `json:"id"`
	ShipmentID int            `json:"shipment_id"`
	Status     ShipmentStatus `json:"status"`
	Note       string         `json:"note"`
	Location   string         `json:"location"`
	UpdatedBy  *int           `json:"updated_by"`
	CreatedAt  time.Time      `json:"created_at"`
}
