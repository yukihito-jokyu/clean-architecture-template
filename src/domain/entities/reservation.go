package entities

import (
	"app/src/domain/value_objects"
	"time"
)

type Reservation struct {
	ID              value_objects.ID
	RoomID          value_objects.ID
	UserID          value_objects.ID
	StartAt         time.Time
	EndAt           time.Time
	NumParticipants value_objects.NumParticipants
	CreatedAt       time.Time
}

func NewReservation(id int, roomID int, userID int, startAt time.Time, endAt time.Time, numParticipants int, createdAt time.Time) (*Reservation, error) {
	rid, err := value_objects.NewID(id)
	if err != nil {
		return nil, err
	}
	rmid, err := value_objects.NewID(roomID)
	if err != nil {
		return nil, err
	}
	uid, err := value_objects.NewID(userID)
	if err != nil {
		return nil, err
	}
	np, err := value_objects.NewNumParticipants(numParticipants)
	if err != nil {
		return nil, err
	}
	return &Reservation{
		ID:              rid,
		RoomID:          rmid,
		UserID:          uid,
		StartAt:         startAt,
		EndAt:           endAt,
		NumParticipants: np,
		CreatedAt:       createdAt,
	}, nil
}

type ReservationRepository interface {
	Create(reservation *Reservation) (*Reservation, error)
	FindByID(id value_objects.ID) (*Reservation, error)
	FindByRoomAndTimeRange(roomID value_objects.ID, startAt, endAt time.Time) ([]*Reservation, error)
	FindByUser(userID value_objects.ID) ([]*Reservation, error)
	FindByDate(date time.Time) ([]*Reservation, error)
	FindByUserAndDate(userID value_objects.ID, date time.Time) ([]*Reservation, error)
	FindAll() ([]*Reservation, error)
	Delete(id value_objects.ID) error
}
