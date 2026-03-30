package sqlite

import (
	"database/sql"
	"errors"
	"log/slog"

	"github.com/jmoiron/sqlx"
)

type Repository[T any] struct {
	db     *sqlx.DB
	logger *slog.Logger
	table  string
}

func NewRepository[T any](db *sqlx.DB, logger *slog.Logger, table string) *Repository[T] {
	return &Repository[T]{db: db, logger: logger, table: table}
}

func (r *Repository[T]) GetByID(id int64) (*T, error) {
	var entity T
	err := r.db.Get(&entity, "SELECT * FROM "+r.table+" WHERE id=?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Info("Repository.GetByID", "element with ID", id, "not found")
			return nil, nil
		}
		return nil, err
	}
	r.logger.Info("Repository.GetByID", "element with ID", id, "found:", entity)
	return &entity, nil
}

func (r *Repository[T]) GetAll() ([]T, error) {
	var entities []T
	err := r.db.Select(&entities, "SELECT * FROM "+r.table)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Info("Repository.GetAll", "no elements in table", r.table)
			return nil, nil
		}
		return nil, err
	}
	r.logger.Info("Repository.GetAll", "elements in table", len(entities))
	return entities, nil
}

func (r *Repository[T]) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM "+r.table+" WHERE id=?", id)
	r.logger.Info("Repository.Delete", "element with ID", id, "deleted")
	return err
}
