package repository

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"database/sql"
	"time"
)

type reservationRepository struct {
	db *sql.DB
}

func NewReservationRepository(db *sql.DB) entities.ReservationRepository {
	return &reservationRepository{db: db}
}

func (r *reservationRepository) Create(reservation *entities.Reservation) (*entities.Reservation, error) {
	var (
		dbID        int
		dbCreatedAt time.Time
	)

	err := r.db.QueryRow(
		`INSERT INTO reservations (room_id, user_id, start_at, end_at, num_participants)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		int(reservation.RoomID), int(reservation.UserID),
		reservation.StartAt, reservation.EndAt,
		int(reservation.NumParticipants),
	).Scan(&dbID, &dbCreatedAt)
	if err != nil {
		return nil, err
	}

	return entities.NewReservation(
		dbID,
		int(reservation.RoomID),
		int(reservation.UserID),
		reservation.StartAt,
		reservation.EndAt,
		int(reservation.NumParticipants),
		dbCreatedAt,
	)
}

func (r *reservationRepository) FindByID(id value_objects.ID) (*entities.Reservation, error) {
	var (
		dbID              int
		dbRoomID          int
		dbUserID          int
		dbStartAt         time.Time
		dbEndAt           time.Time
		dbNumParticipants int
		dbCreatedAt       time.Time
	)

	err := r.db.QueryRow(
		"SELECT id, room_id, user_id, start_at, end_at, num_participants, created_at FROM reservations WHERE id = $1",
		int(id),
	).Scan(&dbID, &dbRoomID, &dbUserID, &dbStartAt, &dbEndAt, &dbNumParticipants, &dbCreatedAt)
	if err != nil {
		return nil, err
	}

	return entities.NewReservation(dbID, dbRoomID, dbUserID, dbStartAt, dbEndAt, dbNumParticipants, dbCreatedAt)
}

func (r *reservationRepository) FindByRoomAndTimeRange(roomID value_objects.ID, startAt, endAt time.Time) ([]*entities.Reservation, error) {
	rows, err := r.db.Query(
		`SELECT id, room_id, user_id, start_at, end_at, num_participants, created_at
		 FROM reservations
		 WHERE room_id = $1 AND start_at < $3 AND end_at > $2`,
		int(roomID), startAt, endAt,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReservations(rows)
}

func (r *reservationRepository) FindByUser(userID value_objects.ID) ([]*entities.Reservation, error) {
	rows, err := r.db.Query(
		`SELECT id, room_id, user_id, start_at, end_at, num_participants, created_at
		 FROM reservations
		 WHERE user_id = $1
		 ORDER BY start_at`,
		int(userID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReservations(rows)
}

func (r *reservationRepository) FindByDate(date time.Time) ([]*entities.Reservation, error) {
	rows, err := r.db.Query(
		`SELECT id, room_id, user_id, start_at, end_at, num_participants, created_at
		 FROM reservations
		 WHERE DATE(start_at) = $1
		 ORDER BY start_at`,
		date.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReservations(rows)
}

func (r *reservationRepository) FindByUserAndDate(userID value_objects.ID, date time.Time) ([]*entities.Reservation, error) {
	rows, err := r.db.Query(
		`SELECT id, room_id, user_id, start_at, end_at, num_participants, created_at
		 FROM reservations
		 WHERE user_id = $1 AND DATE(start_at) = $2
		 ORDER BY start_at`,
		int(userID), date.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReservations(rows)
}

func (r *reservationRepository) FindAll() ([]*entities.Reservation, error) {
	rows, err := r.db.Query(
		`SELECT id, room_id, user_id, start_at, end_at, num_participants, created_at
		 FROM reservations
		 ORDER BY start_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReservations(rows)
}

func (r *reservationRepository) Delete(id value_objects.ID) error {
	_, err := r.db.Exec("DELETE FROM reservations WHERE id = $1", int(id))
	return err
}

func scanReservations(rows *sql.Rows) ([]*entities.Reservation, error) {
	var reservations []*entities.Reservation
	for rows.Next() {
		var (
			dbID              int
			dbRoomID          int
			dbUserID          int
			dbStartAt         time.Time
			dbEndAt           time.Time
			dbNumParticipants int
			dbCreatedAt       time.Time
		)
		if err := rows.Scan(&dbID, &dbRoomID, &dbUserID, &dbStartAt, &dbEndAt, &dbNumParticipants, &dbCreatedAt); err != nil {
			return nil, err
		}
		reservation, err := entities.NewReservation(dbID, dbRoomID, dbUserID, dbStartAt, dbEndAt, dbNumParticipants, dbCreatedAt)
		if err != nil {
			return nil, err
		}
		reservations = append(reservations, reservation)
	}
	return reservations, rows.Err()
}
