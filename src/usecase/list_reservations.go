package usecase

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"context"
	"time"
)

type ReservationOutput struct {
	ID              int       `json:"id"`
	RoomID          int       `json:"room_id"`
	UserID          int       `json:"user_id"`
	StartAt         time.Time `json:"start_at"`
	EndAt           time.Time `json:"end_at"`
	NumParticipants int       `json:"num_participants"`
}

type ListReservationsInput struct {
	UserID *int
	Date   *time.Time
}

type ListReservationsOutput struct {
	Reservations []ReservationOutput `json:"reservations"`
}

type ListReservationsUseCase interface {
	Execute(ctx context.Context, input ListReservationsInput) (*ListReservationsOutput, error)
}

type listReservationsInteractor struct {
	reservationRepo entities.ReservationRepository
}

func NewListReservationsInteractor(r entities.ReservationRepository) ListReservationsUseCase {
	return &listReservationsInteractor{
		reservationRepo: r,
	}
}

func (i *listReservationsInteractor) Execute(ctx context.Context, input ListReservationsInput) (*ListReservationsOutput, error) {
	var reservations []*entities.Reservation
	var err error

	switch {
	case input.UserID != nil && input.Date != nil:
		uid, idErr := value_objects.NewID(*input.UserID)
		if idErr != nil {
			return nil, idErr
		}
		reservations, err = i.reservationRepo.FindByUserAndDate(uid, *input.Date)
	case input.UserID != nil:
		uid, idErr := value_objects.NewID(*input.UserID)
		if idErr != nil {
			return nil, idErr
		}
		reservations, err = i.reservationRepo.FindByUser(uid)
	case input.Date != nil:
		reservations, err = i.reservationRepo.FindByDate(*input.Date)
	default:
		reservations, err = i.reservationRepo.FindAll()
	}

	if err != nil {
		return nil, err
	}

	output := make([]ReservationOutput, len(reservations))
	for idx, r := range reservations {
		output[idx] = ReservationOutput{
			ID:              int(r.ID),
			RoomID:          int(r.RoomID),
			UserID:          int(r.UserID),
			StartAt:         r.StartAt,
			EndAt:           r.EndAt,
			NumParticipants: int(r.NumParticipants),
		}
	}

	return &ListReservationsOutput{Reservations: output}, nil
}
