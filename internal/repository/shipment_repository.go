package repository

import (
	"adt-shipment-tracker/internal/domain"
	"database/sql"
	"fmt"
	"time"
)

type ShipmentRepository interface {
	Create(shipment *domain.Shipment) error
	FindByID(id int) (*domain.Shipment, error)
	FindByTrackingNumber(trackingNumber string) (*domain.Shipment, error)
	FindAll() ([]*domain.Shipment, error)
	UpdateStatus(id int, status domain.ShipmentStatus) error
	CountToday() (int, error)
}

type shipmentRepository struct {
	db *sql.DB
}

func NewShipmentRepository(db *sql.DB) ShipmentRepository {
	return &shipmentRepository{db}
}

func (r *shipmentRepository) Create(shipment *domain.Shipment) error {
	query := `INSERT INTO shipments (
tracking_number, sender_name, sender_phone, receiver_name, receiver_phone, origin,destination, description, weight_kg, driver_id,status,created_at, updated_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$9,$10,$11,$12) RETURNING id`

	now := time.Now()
	return r.db.QueryRow(query,
		shipment.TrackingNumber,
		shipment.SenderName, shipment.SenderPhone, shipment.ReceiverName, shipment.ReceiverPhone, shipment.Origin, shipment.Destination, shipment.Description, shipment.WeightKg, shipment.DriverID,
		shipment.Status, now).Scan(&shipment.ID)
}

func (r *shipmentRepository) FindByID(id int) (*domain.Shipment, error) {
	query := `SELECT id, tracking_number, sender_name,sender_phone,receiver_name,receiver_phone,origin,destination,description,weight_kg,driver_id,status,created_at,updated_at
FROM shipments 
WHERE id = $1 AND deleted_at IS NULL`

	s := &domain.Shipment{}

	err := r.db.QueryRow(query, id).Scan(
		&s.ID, &s.TrackingNumber, &s.SenderName, &s.SenderPhone,
		&s.ReceiverName, &s.ReceiverPhone, &s.Origin, &s.Destination,
		&s.Description, &s.WeightKg, &s.DriverID, &s.Status,
		&s.CreatedAt, &s.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *shipmentRepository) FindByTrackingNumber(trackingNumber string) (*domain.Shipment, error) {
	query := `
		SELECT id, tracking_number, sender_name, sender_phone,
			receiver_name, receiver_phone, origin, destination,
			description, weight_kg, courier_id, status, created_at, updated_at
		FROM shipments
		WHERE tracking_number = $1 AND deleted_at IS NULL
	`

	s := &domain.Shipment{}

	err := r.db.QueryRow(query, trackingNumber).Scan(
		&s.ID, &s.TrackingNumber, &s.SenderName, &s.SenderPhone,
		&s.ReceiverName, &s.ReceiverPhone, &s.Origin, &s.Destination,
		&s.Description, &s.WeightKg, &s.DriverID, &s.Status,
		&s.CreatedAt, &s.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return s, nil
}

func (r *shipmentRepository) FindAll() ([]*domain.Shipment, error) {
	query := `
		SELECT id, tracking_number, sender_name, sender_phone,
			receiver_name, receiver_phone, origin, destination,
			description, weight_kg, courier_id, status, created_at, updated_at
		FROM shipments
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shipments []*domain.Shipment

	for rows.Next() {
		s := &domain.Shipment{}
		if err := rows.Scan(
			&s.ID, &s.TrackingNumber, &s.SenderName, &s.SenderPhone,
			&s.ReceiverName, &s.ReceiverPhone, &s.Origin, &s.Destination,
			&s.Description, &s.WeightKg, &s.DriverID, &s.Status,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		shipments = append(shipments, s)
	}
	return shipments, err
}

func (r *shipmentRepository) UpdateStatus(id int, status domain.ShipmentStatus) error {
	query := `UPDATE shipments SET status = $1, updated_at = $2 
	WHERE id = $3 AND deleted_at IS NULL`

	_, err := r.db.Exec(query, status, time.Now(), id)
	return err
}

func (r *shipmentRepository) CountToday() (int, error) {
	query := `SELECT COUNT(*) FROM shipments WHERE DATE(created_at) = CURRENT_DATE`

	var count int
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

func GenerateTrackingNumber(count int) string {
	date := time.Now().Format("20060102")
	return fmt.Sprintf("ADT-%s-%04d", date, count+1)
}
