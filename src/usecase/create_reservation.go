package usecase

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"context"
	"errors"
	"time"
)

var (
	ErrOverlappingReservation = errors.New("指定された時間帯は既に予約されています")
	ErrExceedsCapacity        = errors.New("参加人数が会議室の定員を超えています")
	ErrInvalidTimeIncrement   = errors.New("予約時間は30分単位で指定してください")
	ErrPastReservation        = errors.New("過去の時間の予約はできません")
)

type CreateReservationInput struct {
	RoomID          int
	UserID          int
	StartAt         time.Time
	EndAt           time.Time
	NumParticipants int
}

type CreateReservationOutput struct {
	ID              int       `json:"id"`
	RoomID          int       `json:"room_id"`
	UserID          int       `json:"user_id"`
	StartAt         time.Time `json:"start_at"`
	EndAt           time.Time `json:"end_at"`
	NumParticipants int       `json:"num_participants"`
}

type CreateReservationUseCase interface {
	Execute(ctx context.Context, input CreateReservationInput) (*CreateReservationOutput, error)
}

type createReservationInteractor struct {
	reservationRepo entities.ReservationRepository
	roomRepo        entities.RoomRepository
	userRepo        entities.UserRepository
}

func NewCreateReservationInteractor(
	reservationRepo entities.ReservationRepository,
	roomRepo entities.RoomRepository,
	userRepo entities.UserRepository,
) CreateReservationUseCase {
	return &createReservationInteractor{
		reservationRepo: reservationRepo,
		roomRepo:        roomRepo,
		userRepo:        userRepo,
	}
}

func (i *createReservationInteractor) Execute(ctx context.Context, input CreateReservationInput) (*CreateReservationOutput, error) {
	// 1. 時間の妥当性チェック
	if !input.StartAt.Before(input.EndAt) {
		return nil, errors.New("開始時間は終了時間より前である必要があります")
	}

	// 2. 30分単位チェック
	if !isThirtyMinuteIncrement(input.StartAt) || !isThirtyMinuteIncrement(input.EndAt) {
		return nil, ErrInvalidTimeIncrement
	}

	// 3. 過去日付チェック
	if !input.StartAt.After(time.Now()) {
		return nil, ErrPastReservation
	}

	// 4. バリデーション: 各IDと参加人数
	roomID, err := value_objects.NewID(input.RoomID)
	if err != nil {
		return nil, err
	}
	userID, err := value_objects.NewID(input.UserID)
	if err != nil {
		return nil, err
	}
	_, err = value_objects.NewNumParticipants(input.NumParticipants)
	if err != nil {
		return nil, err
	}

	// 5. ユーザーの存在確認
	_, err = i.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	// 6. 会議室の取得 + 定員チェック
	room, err := i.roomRepo.FindByID(roomID)
	if err != nil {
		return nil, err
	}
	if input.NumParticipants > int(room.Capacity) {
		return nil, ErrExceedsCapacity
	}

	// 7. 重複チェック
	overlapping, err := i.reservationRepo.FindByRoomAndTimeRange(roomID, input.StartAt, input.EndAt)
	if err != nil {
		return nil, err
	}
	if len(overlapping) > 0 {
		return nil, ErrOverlappingReservation
	}

	// 8. 予約エンティティ作成
	reservation, err := entities.NewReservation(
		0, input.RoomID, input.UserID,
		input.StartAt, input.EndAt, input.NumParticipants,
		time.Now(),
	)
	if err != nil {
		return nil, err
	}

	// 9. DBに保存
	created, err := i.reservationRepo.Create(reservation)
	if err != nil {
		return nil, err
	}

	return &CreateReservationOutput{
		ID:              int(created.ID),
		RoomID:          int(created.RoomID),
		UserID:          int(created.UserID),
		StartAt:         created.StartAt,
		EndAt:           created.EndAt,
		NumParticipants: int(created.NumParticipants),
	}, nil
}

func isThirtyMinuteIncrement(t time.Time) bool {
	return t.Minute()%30 == 0 && t.Second() == 0 && t.Nanosecond() == 0
}
