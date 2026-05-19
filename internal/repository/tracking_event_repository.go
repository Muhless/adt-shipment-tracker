package repository

import (
	"adt-shipment-tracker/internal/domain"
	"database/sql"
	"time"
)

type TrackingEventRepository interface {
	Create(event *domain.TrackingEvent) error
	FindByShipmentID(shipmentID int) ([]*domain.TrackingEvent, error)
}

type trackingEventRepository struct {
	db *sql.DB
}

func NewTrackingEventShipment(db *sql.DB) ShipmentRepository {
	return &shipmentRepository{db}
}

func (r *trackingEventRepository) Create(event *domain.TrackingEvent) error {
	query := `INSERT INTO tracking_events (shipment_id, status, note, location,updated_by,created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`

	return r.db.QueryRow(query,
		event.ShipmentID,
		event.Status,
		event.Note,
		event.Location,
		event.UpdatedBy,
		time.Now(),
	).Scan(&event.ID)
}

func (r *trackingEventRepository) FindByShipmentID(shipmentID int) ([]*domain.TrackingEvent, error) {
	query := `SELECT id,shipment_id, status,notes, location,updated_by,created_at
	FROM tracking_events
	WHERE shipment_id = $1
	ORDER BY created_at ASC`

	rows, err := r.db.Query(query, shipmentID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var events []*domain.TrackingEvent
	for rows.Next() {
		e := &domain.TrackingEvent{}
		if err := rows.Scan(
			&e.ID, &e.ShipmentID, &e.Status, &e.Note, &e.Location, &e.UpdatedBy, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil

}
