package usecase

import (
	"app/src/domain/entities"
	"context"
)

type RoomOutput struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Capacity   int    `json:"capacity"`
	Equipments string `json:"equipments"`
}

type ListRoomsOutput struct {
	Rooms []RoomOutput `json:"rooms"`
}

type ListRoomsUseCase interface {
	Execute(ctx context.Context) (*ListRoomsOutput, error)
}

type listRoomsInteractor struct {
	roomRepo entities.RoomRepository
}

func NewListRoomsInteractor(r entities.RoomRepository) ListRoomsUseCase {
	return &listRoomsInteractor{
		roomRepo: r,
	}
}

func (i *listRoomsInteractor) Execute(ctx context.Context) (*ListRoomsOutput, error) {
	rooms, err := i.roomRepo.FindAll()
	if err != nil {
		return nil, err
	}

	output := make([]RoomOutput, len(rooms))
	for idx, room := range rooms {
		output[idx] = RoomOutput{
			ID:         int(room.ID),
			Name:       string(room.Name),
			Capacity:   int(room.Capacity),
			Equipments: room.Equipments,
		}
	}

	return &ListRoomsOutput{Rooms: output}, nil
}
