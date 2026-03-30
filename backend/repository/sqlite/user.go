package sqlite

import (
	"database/sql"
	"errors"
	"flight-management/model"
	"log/slog"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	Repository[model.User]
}

func NewUserRepository(db *sqlx.DB, logger *slog.Logger) *UserRepository {
	return &UserRepository{
		Repository: Repository[model.User]{
			db:     db,
			logger: logger,
			table:  "Users",
		},
	}
}

func (r *UserRepository) Add(user *model.User) error {
	res, err := r.db.NamedExec(
		"INSERT INTO Users (Email, Username, Password) VALUES (:Email, :Username, :Password)",
		user,
	)
	if err != nil {
		r.logger.Error("Add user failed", "err", err)
		return err
	}
	user.ID, _ = res.LastInsertId()
	r.logger.Info("User added", "id", user.ID)
	return nil
}

func (r *UserRepository) Update(user *model.User) error {
	_, err := r.db.NamedExec(
		"UPDATE Users SET Email=:Email, Username=:Username, Password=:Password WHERE ID=:ID",
		user,
	)
	if err != nil {
		r.logger.Error("Update user failed", "id", user.ID, "err", err)
		return err
	}
	r.logger.Info("User updated", "id", user.ID)
	return nil
}

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Get(&user, "SELECT * FROM Users WHERE Username=?", username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Info("User not found", "username", username)
			return nil, nil
		}
		r.logger.Error("FindByUsername failed", "username", username, "err", err)
		return nil, err
	}
	r.logger.Info("User found", "username", username)
	return &user, nil
}
