package service

import (
	"flight-management/model"
	"flight-management/repository"
	"fmt"
	"log/slog"
)

type PurchaseService struct {
	purchaseRepo repository.PurchaseRepository
	flightRepo   repository.FlightRepository
	logger       *slog.Logger
}

func NewPurchaseService(purchaseRepo repository.PurchaseRepository, flightRepo repository.FlightRepository, logger *slog.Logger) *PurchaseService {
	return &PurchaseService{
		purchaseRepo: purchaseRepo,
		flightRepo:   flightRepo,
		logger:       logger,
	}
}

func (s *PurchaseService) GetPurchaseByID(id int64) (*model.Purchase, error) {
	purchase, err := s.purchaseRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return purchase, nil
}

func (s *PurchaseService) GetAllPurchases() ([]model.Purchase, error) {
	purchases, err := s.purchaseRepo.GetAll()
	if err != nil {
		return nil, err
	}
	return purchases, nil
}

func (s *PurchaseService) CreatePurchase(purchase *model.Purchase) error {
	flight, err := s.flightRepo.GetByID(purchase.FlightID)
	if err != nil {
		return fmt.Errorf("CreatePurchase: could not fetch flight: %w", err)
	}
	if flight == nil {
		return fmt.Errorf("CreatePurchase: flight %d does not exist", purchase.FlightID)
	}
	if flight.AvailableSeats < purchase.SeatsReserved {
		return fmt.Errorf("CreatePurchase: flight %d doesn't have enough seats (requested %d, available %d)",
			purchase.FlightID, purchase.SeatsReserved, flight.AvailableSeats)
	}

	err = s.purchaseRepo.Add(purchase)
	if err != nil {
		return fmt.Errorf("CreatePurchase: %w", err)
	}

	// Decrement available seats on the flight
	newSeats := flight.AvailableSeats - purchase.SeatsReserved
	if err := s.flightRepo.UpdateSeats(flight.ID, newSeats); err != nil {
		return fmt.Errorf("CreatePurchase: could not update seats: %w", err)
	}

	s.logger.Info("Purchase created", "purchaseID", purchase.ID, "flightID", flight.ID, "seatsRemaining", newSeats)
	return nil
}

func (s *PurchaseService) UpdatePurchase(purchase *model.Purchase) error {
	oldPurchase, err := s.purchaseRepo.GetByID(purchase.ID)
	if err != nil {
		return fmt.Errorf("UpdatePurchase: could not fetch old purchase: %w", err)
	}
	if oldPurchase == nil {
		return fmt.Errorf("UpdatePurchase: purchase %d does not exist", purchase.ID)
	}

	flight, err := s.flightRepo.GetByID(purchase.FlightID)
	if err != nil {
		return fmt.Errorf("UpdatePurchase: could not fetch flight: %w", err)
	}
	if flight == nil {
		return fmt.Errorf("UpdatePurchase: flight %d does not exist", purchase.FlightID)
	}

	seatDifference := purchase.SeatsReserved - oldPurchase.SeatsReserved
	if flight.AvailableSeats < seatDifference {
		return fmt.Errorf("UpdatePurchase: not enough seats, requested %d extra but only %d available", seatDifference, flight.AvailableSeats)
	}

	if err := s.purchaseRepo.Update(purchase); err != nil {
		return fmt.Errorf("UpdatePurchase: %w", err)
	}

	if err := s.flightRepo.UpdateSeats(flight.ID, flight.AvailableSeats-seatDifference); err != nil {
		return fmt.Errorf("UpdatePurchase: could not update seats: %w", err)
	}

	return nil
}

func (s *PurchaseService) DeletePurchase(id int64) error {
	err := s.purchaseRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("DeletePurchase: %w", err)
	}
	return nil
}
