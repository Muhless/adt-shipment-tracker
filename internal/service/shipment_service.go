package service

import (
	"adt-shipment-tracker/internal/domain"
	"adt-shipment-tracker/internal/repository"
	"errors"
)

type ShipmentService interface {
	CreateShipment(input CreateShipmentInput) (*domain.Shipment, error)
	GetShipmentByID(id int) (*domain.Shipment, error)
	GetShipmentByTrackingNumber(trackingNumber string) (*domain.Shipment, error)
	GetAllShipment() ([]*domain.Shipment, error)
	UpdateStatus(id int, status domain.ShipmentStatus, note, location string, updatedBy int) error
}

type CreateShipmentInput struct {
	SenderName    string
	SenderPhone   string
	ReceiverName  string
	ReceiverPhone string
	Origin        string
	Destination   string
	Description   string
	WeightKg      float64
	DriverID      *int
}

type shipmentService struct {
	shipmentRepo repository.ShipmentRepository
	trackingRepo repository.TrackingEventRepository
}

func NewShipmentService(shipmentRepo repository.ShipmentRepository, trackingRepo repository.TrackingEventRepository) ShipmentService {
	return &shipmentService{shipmentRepo, trackingRepo}
}

func (s *shipmentService) CreateShipment(input CreateShipmentInput) (*domain.Shipment, error) {
	count, err := s.shipmentRepo.CountToday()
	if err != nil {
		return nil, err
	}
	shipment := &domain.Shipment{
		TrackingNumber: repository.GenerateTrackingNumber(count),
		SenderName:     input.SenderName,
		SenderPhone:    input.SenderPhone,
		ReceiverName:   input.ReceiverName,
		ReceiverPhone:  input.ReceiverPhone,
		Origin:         input.Origin,
		Destination:    input.Destination,
		Description:    input.Description,
		WeightKg:       input.WeightKg,
		DriverID:       input.DriverID,
		Status:         domain.StatusPending,
	}

	if err := s.shipmentRepo.Create(shipment); err != nil {
		return nil, err
	}

	event := &domain.TrackingEvent{
		ShipmentID: shipment.ID,
		Status:     domain.StatusPending,
		Note:       "Shipment created",
		Location:   input.Origin,
	}
	s.trackingRepo.Create(event)
	return shipment, nil
}

func (s *shipmentService) GetShipmentByID(id int) (*domain.Shipment, error) {
	shipment, err := s.shipmentRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if shipment == nil {
		return nil, errors.New("shipment not found")
	}

	return shipment, nil
}

func (s *shipmentService) GetShipmentByTrackingNumber(trackingNumber string) (*domain.Shipment, error) {
	shipment, err := s.shipmentRepo.FindByTrackingNumber(trackingNumber)

	if err != nil {
		return nil, err
	}

	if shipment == nil {
		return nil, errors.New("shipment not found")
	}
	return shipment, nil
}

func (s *shipmentService) GetAllShipment() ([]*domain.Shipment, error) {
	return s.shipmentRepo.FindAll()
}

func (s *shipmentService) UpdateStatus(id int, status domain.ShipmentStatus, note, location string, updatedBy int) error {

	shipment, err := s.shipmentRepo.FindByID(id)
	if err != nil {
		return err
	}

	if shipment == nil {
		return errors.New("shipment bot found")
	}

	if err := s.shipmentRepo.UpdateStatus(id, status); err != nil {
		return err
	}

	// insert event tracking status
	event := &domain.TrackingEvent{
		ShipmentID: shipment.ID,
		Status:     status,
		Note:       note,
		Location:   location,
		UpdatedBy:  &updatedBy,
	}
	return s.trackingRepo.Create(event)

}
