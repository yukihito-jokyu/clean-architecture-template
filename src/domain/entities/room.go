package entities

import "app/src/domain/value_objects"

type Room struct {
	ID         value_objects.ID
	Name       value_objects.RoomName
	Capacity   value_objects.Capacity
	Equipments string
}

func NewRoom(id int, name string, capacity int, equipments string) (*Room, error) {
	rid, err := value_objects.NewID(id)
	if err != nil {
		return nil, err
	}
	rname, err := value_objects.NewRoomName(name)
	if err != nil {
		return nil, err
	}
	cap, err := value_objects.NewCapacity(capacity)
	if err != nil {
		return nil, err
	}
	return &Room{
		ID:         rid,
		Name:       rname,
		Capacity:   cap,
		Equipments: equipments,
	}, nil
}

type RoomRepository interface {
	FindByID(id value_objects.ID) (*Room, error)
	FindAll() ([]*Room, error)
}
