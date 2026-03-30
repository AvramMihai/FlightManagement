package repository

import (
	"flight-management/model"
	"time"
)

type GenericRepository[T any] interface {
	GetByID(id int64) (*T, error)
	Delete(id int64) error
	GetAll() ([]T, error)
}

type UserRepository interface {
	GenericRepository[model.User]
	Add(user *model.User) error
	Update(user *model.User) error
	FindByUsername(username string) (*model.User, error)
}

type FlightRepository interface {
	GenericRepository[model.Flight]
	Add(flight *model.Flight) error
	Update(flight *model.Flight) error
	FindByDestinationAndTime(destination string, date time.Time) ([]model.Flight, error)
	UpdateSeats(flightID int64, remainingSeats int) error
}

type PurchaseRepository interface {
	GenericRepository[model.Purchase]
	Add(purchase *model.Purchase) error
	Update(purchase *model.Purchase) error
	GetAllWithFlightID(flightID int64) ([]model.Purchase, error)
}
