package repository

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"database/sql"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) entities.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByID(id value_objects.ID) (*entities.User, error) {
	var (
		dbID   int
		dbName string
		dbEmail string
	)

	err := r.db.QueryRow("SELECT id, name, email FROM users WHERE id = $1", int(id)).Scan(&dbID, &dbName, &dbEmail)
	if err != nil {
		return nil, err
	}

	return entities.NewUser(dbID, dbName, dbEmail)
}
