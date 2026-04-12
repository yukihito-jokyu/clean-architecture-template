package value_objects

import "errors"

type ID int

func NewID(value int) (ID, error) {
	if value < 1 {
		return 0, errors.New("IDは1以上の整数である必要があります")
	}
	return ID(value), nil
}
