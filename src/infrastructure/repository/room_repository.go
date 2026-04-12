package repository

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"database/sql"
)

type roomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) entities.RoomRepository {
	return &roomRepository{db: db}
}

func (r *roomRepository) FindByID(id value_objects.ID) (*entities.Room, error) {
	var (
		dbID          int
		dbName        string
		dbCapacity    int
		dbEquipments  string
	)

	err := r.db.QueryRow("SELECT id, name, capacity, equipments FROM rooms WHERE id = $1", int(id)).Scan(&dbID, &dbName, &dbCapacity, &dbEquipments)
	if err != nil {
		return nil, err
	}

	return entities.NewRoom(dbID, dbName, dbCapacity, dbEquipments)
}

func (r *roomRepository) FindAll() ([]*entities.Room, error) {
	rows, err := r.db.Query("SELECT id, name, capacity, equipments FROM rooms ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*entities.Room
	for rows.Next() {
		var (
			dbID         int
			dbName       string
			dbCapacity   int
			dbEquipments string
		)
		if err := rows.Scan(&dbID, &dbName, &dbCapacity, &dbEquipments); err != nil {
			return nil, err
		}
		room, err := entities.NewRoom(dbID, dbName, dbCapacity, dbEquipments)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	return rooms, rows.Err()
}
