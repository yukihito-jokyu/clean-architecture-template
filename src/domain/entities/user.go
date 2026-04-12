package entities

import "app/src/domain/value_objects"

type User struct {
	ID    value_objects.ID
	Name  value_objects.Username
	Email value_objects.Email
}

func NewUser(id int, name, email string) (*User, error) {
	uid, err := value_objects.NewID(id)
	if err != nil {
		return nil, err
	}
	uname, err := value_objects.NewUsername(name)
	if err != nil {
		return nil, err
	}
	emailVO, err := value_objects.NewEmail(email)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:    uid,
		Name:  uname,
		Email: emailVO,
	}, nil
}

type UserRepository interface {
	FindByID(id value_objects.ID) (*User, error)
}
