package value_objects

import "errors"

type NumParticipants int

func NewNumParticipants(value int) (NumParticipants, error) {
	if value < 1 {
		return 0, errors.New("参加人数は1名以上である必要があります")
	}
	return NumParticipants(value), nil
}
