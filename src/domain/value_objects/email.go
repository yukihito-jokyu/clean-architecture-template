package value_objects

import (
	"errors"
	"regexp"
)

type Email string

var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func NewEmail(value string) (Email, error) {
	if len(value) == 0 || len(value) > 255 {
		return "", errors.New("メールアドレスは1文字以上255文字以内で入力してください")
	}
	if !emailRegex.MatchString(value) {
		return "", errors.New("メールアドレスの形式が正しくありません")
	}
	return Email(value), nil
}
