package value_objects

import (
	"errors"
	"unicode/utf8"
)

type RoomName string

func NewRoomName(value string) (RoomName, error) {
	size := utf8.RuneCountInString(value)
	if size < 1 || size > 100 {
		return "", errors.New("会議室名は1文字以上100文字以内で入力してください")
	}
	return RoomName(value), nil
}
