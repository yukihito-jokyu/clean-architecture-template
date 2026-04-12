package value_objects

import (
	"errors"
	"unicode/utf8"
)

type Username string

func NewUsername(value string) (Username, error) {
	size := utf8.RuneCountInString(value)
	if size < 1 || size > 100 {
		return "", errors.New("ユーザー名は1文字以上100文字以内で入力してください")
	}
	return Username(value), nil
}
