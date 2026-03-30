package service

import (
	"flight-management/model"
	"flight-management/repository"
	"log/slog"
	"time"
)

type FlightService struct {
	purchaseRepo repository.PurchaseRepository
	flightRepo   repository.FlightRepository
	logger       *slog.Logger
}

func NewFlightService(flightRepo repository.FlightRepository, purchaseRepo repository.PurchaseRepository, logger *slog.Logger) *FlightService {
	return &FlightService{
		flightRepo:   flightRepo,
		purchaseRepo: purchaseRepo,
		logger:       logger,
	}
}

func (s *FlightService) GetFlightByID(id int64) (*model.Flight, error) {
	flight, err := s.flightRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return flight, nil
}

func (s *FlightService) GetAllFlights() ([]model.Flight, error) {
	flights, err := s.flightRepo.GetAll()
	if err != nil {
		return nil, err
	}
	return flights, nil
}

// GetAvailableFlights returns only flights with AvailableSeats > 0.
func (s *FlightService) GetAvailableFlights() ([]model.Flight, error) {
	flights, err := s.flightRepo.GetAll()
	if err != nil {
		return nil, err
	}
	var available []model.Flight
	for _, f := range flights {
		if f.AvailableSeats > 0 {
			available = append(available, f)
		}
	}
	return available, nil
}

func (s *FlightService) CreateFlight(flight *model.Flight) error {
	return s.flightRepo.Add(flight)
}

func (s *FlightService) UpdateFlight(flight *model.Flight) error {
	return s.flightRepo.Update(flight)
}

func (s *FlightService) DeleteFlight(id int64) error {
	err := s.flightRepo.Delete(id)
	if err != nil {
		return err
	}
	_ = s.purchaseRepo.Delete(id)
	return nil
}

func (s *FlightService) FindByDestinationAndTime(destination string, date time.Time) ([]model.Flight, error) {
	flights, err := s.flightRepo.FindByDestinationAndTime(destination, date)
	if err != nil {
		return nil, err
	}
	return flights, nil
}
