package service

import (
	"adt-shipment-tracker/internal/domain"
	"adt-shipment-tracker/internal/repository"
)

type TrackingService interface {
	GetTrackingHistory(shipmentID int) ([]*domain.TrackingEvent, error)
}

type trackingService struct {
	trackingEventRepo repository.TrackingEventRepository
}

func NewTrackingService(trackingEventRepo repository.TrackingEventRepository) TrackingService {
	return &trackingService{trackingEventRepo}
}

func (s *trackingService) GetTrackingHistory(shipmentID int) ([]*domain.TrackingEvent, error) {
	return s.trackingEventRepo.FindByShipmentID(shipmentID)
}
