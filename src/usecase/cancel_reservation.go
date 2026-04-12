package usecase

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"context"
	"errors"
	"time"
)

var (
	ErrCancellationTooLate = errors.New("開始時刻の15分前以降はキャンセルできません")
	ErrUnauthorized        = errors.New("この予約をキャンセルする権限がありません")
)

type CancelReservationInput struct {
	ID     int
	UserID int
}

type CancelReservationUseCase interface {
	Execute(ctx context.Context, input CancelReservationInput) error
}

type cancelReservationInteractor struct {
	reservationRepo entities.ReservationRepository
}

func NewCancelReservationInteractor(r entities.ReservationRepository) CancelReservationUseCase {
	return &cancelReservationInteractor{
		reservationRepo: r,
	}
}

func (i *cancelReservationInteractor) Execute(ctx context.Context, input CancelReservationInput) error {
	id, err := value_objects.NewID(input.ID)
	if err != nil {
		return err
	}

	userID, err := value_objects.NewID(input.UserID)
	if err != nil {
		return err
	}

	// 1. 予約の取得
	reservation, err := i.reservationRepo.FindByID(id)
	if err != nil {
		return err
	}

	// 2. 所有者チェック
	if reservation.UserID != userID {
		return ErrUnauthorized
	}

	// 3. 15分前ルール
	if time.Until(reservation.StartAt) < 15*time.Minute {
		return ErrCancellationTooLate
	}

	// 4. 削除
	return i.reservationRepo.Delete(id)
}
