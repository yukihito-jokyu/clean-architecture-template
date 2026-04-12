package value_objects

import "errors"

type Capacity int

func NewCapacity(value int) (Capacity, error) {
	if value < 1 {
		return 0, errors.New("収容人数は1名以上である必要があります")
	}
	return Capacity(value), nil
}
