package repository

import (
	"flight-management/model"
	"time"
)

type UserRepository interface {
	FindByUsername(username string) (*model.User, error)
}

type FlightRepository interface {
	FindAll() ([]model.Flight, error)
	FindByCriteria(destination string, date time.Time) ([]model.Flight, error)
	UpdateSeats(flightID int64, remainingSeats int) error
	FindByID(id int64) (*model.Flight, error)
}

type PurchaseRepository interface {
	Save(p *model.Purchase) error
}
