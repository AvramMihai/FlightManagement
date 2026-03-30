package sqlite

import (
	"flight-management/model"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type FlightRepository struct {
	Repository[model.Flight]
}

func NewFlightRepository(db *sqlx.DB, logger *slog.Logger) *FlightRepository {
	return &FlightRepository{
		Repository: *NewRepository[model.Flight](db, logger, "Flights"),
	}
}

func (r *FlightRepository) Add(flight *model.Flight) error {
	response, err := r.db.NamedExec(
		"INSERT INTO Flights (DepartureTime, DestinationAirport, DepartureAirport, AvailableSeats) VALUES (:DepartureTime, :DestinationAirport, :DepartureAirport, :AvailableSeats)",
		flight,
	)
	if err != nil {
		r.logger.Error("Flight", err)
		return err
	}
	flight.ID, err = response.LastInsertId()
	if err != nil {
		r.logger.Error("Flight", err)
	}
	r.logger.Info("Flight added", "id", flight.ID)
	return nil
}

func (r *FlightRepository) Update(flight *model.Flight) error {
	_, err := r.db.NamedExec(
		"UPDATE Flights SET DepartureTime=:DepartureTime, DestinationAirport=:DestinationAirport, DepartureAirport=:DepartureAirport WHERE id=:ID",
		flight,
	)
	if err != nil {
		r.logger.Error("Flight update failed", "err", err)
		return err
	}
	r.logger.Info("Flight updated", "id", flight.ID)
	return nil
}

func (r *FlightRepository) FindByDestinationAndTime(destination string, date time.Time) ([]model.Flight, error) {
	var flights []model.Flight
	err := r.db.Select(&flights,
		"SELECT * FROM Flights WHERE DestinationAirport=? AND DATE(DepartureTime)=?",
		destination, date.Format("2006-01-02"),
	)
	if err != nil {
		r.logger.Error("FindByDestinationAndTime failed", "destination", destination, "date", date.Format("2006-01-02"), "err", err)
		return nil, err
	}
	r.logger.Info("FindByDestinationAndTime", "destination", destination, "date", date, "count", len(flights))
	return flights, nil
}

func (r *FlightRepository) UpdateSeats(flightID int64, remainingSeats int) error {
	_, err := r.db.Exec(
		"UPDATE Flights SET AvailableSeats=? WHERE ID=?",
		remainingSeats, flightID,
	)
	if err != nil {
		r.logger.Error("UpdateSeats failed", "flightID", flightID, "err", err)
		return err
	}
	r.logger.Info("UpdateSeats successful", "flightID", flightID, "remainingSeats", remainingSeats)
	return nil
}
