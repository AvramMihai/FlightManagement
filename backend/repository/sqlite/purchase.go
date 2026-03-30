package sqlite

import (
	"database/sql"
	"errors"
	"flight-management/model"
	"log/slog"

	"github.com/jmoiron/sqlx"
)

type PurchaseRepository struct {
	Repository[model.Purchase]
}

func (r *PurchaseRepository) Add(purchase *model.Purchase) error {
	res, err := r.db.NamedExec(
		"INSERT INTO Purchases (FlightID, CustomerName, TouristNames, BillingAddress, SeatsReserved) VALUES (:FlightID, :CustomerName, :TouristNames, :BillingAddress, :SeatsReserved)",
		purchase,
	)
	//TODO add special error for when foreign id doesn't exist
	if err != nil {
		r.logger.Error("Add purchase failed", "err", err)
		return err
	}
	purchase.ID, _ = res.LastInsertId()
	r.logger.Info("Purchase added", "id", purchase.ID)
	return nil
}

func (r *PurchaseRepository) Update(purchase *model.Purchase) error {
	_, err := r.db.NamedExec(
		"UPDATE Purchases SET FlightID=:FlightID, CustomerName=:CustomerName, TouristNames=:TouristNames, BillingAddress=:BillingAddress, SeatsReserved=:SeatsReserved WHERE ID=:ID",
		purchase,
	)
	if err != nil {
		r.logger.Error("Update purchase failed", "id", purchase.ID, "err", err)
		return err
	}
	r.logger.Info("Purchase updated", "id", purchase.ID)
	return nil
}

func (r *PurchaseRepository) GetAllWithFlightID(id int64) ([]model.Purchase, error) {
	var purchases []model.Purchase
	err := r.db.Get(purchases, "SELECT * FROM Purchases WHERE FlightID=?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Info("Repository.GetAllWithFlightID", "no flights with", id, "found")
			return nil, nil
		}
		return nil, err
	}
	r.logger.Info("Repository.GetByID", "Flights with ID", id, "found")
	return purchases, nil
}

func NewPurchaseRepository(db *sqlx.DB, logger *slog.Logger) *PurchaseRepository {
	return &PurchaseRepository{
		Repository: Repository[model.Purchase]{
			db:     db,
			logger: logger,
			table:  "Purchases",
		},
	}
}
