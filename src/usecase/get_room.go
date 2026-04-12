package usecase

import (
	"app/src/domain/entities"
	"app/src/domain/value_objects"
	"context"
)

type GetRoomInput struct {
	ID int
}

type GetRoomOutput struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Capacity   int    `json:"capacity"`
	Equipments string `json:"equipments"`
}

type GetRoomUseCase interface {
	Execute(ctx context.Context, input GetRoomInput) (*GetRoomOutput, error)
}

type getRoomInteractor struct {
	roomRepo entities.RoomRepository
}

func NewGetRoomInteractor(r entities.RoomRepository) GetRoomUseCase {
	return &getRoomInteractor{
		roomRepo: r,
	}
}

func (i *getRoomInteractor) Execute(ctx context.Context, input GetRoomInput) (*GetRoomOutput, error) {
	id, err := value_objects.NewID(input.ID)
	if err != nil {
		return nil, err
	}

	room, err := i.roomRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return &GetRoomOutput{
		ID:         int(room.ID),
		Name:       string(room.Name),
		Capacity:   int(room.Capacity),
		Equipments: room.Equipments,
	}, nil
}
