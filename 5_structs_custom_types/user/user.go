package user

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName string
	birthDate string
	createdAt time.Time
}

func (user User) OutputUserDetails() {
	fmt.Println(user.firstName)
	fmt.Println(user.lastName)
	fmt.Println(user.birthDate)
}

func (user *User) ClearUsername() {
	user.firstName = ""
	user.lastName = ""
}

func NewUser(firstName string, lastName string, birthDate string) (*User, error) {
	if firstName == "" || lastName == "" || birthDate == "" {
		return nil, errors.New("all parameters must have values")
	}

	return &User{
		firstName: firstName,
		lastName: lastName,
		birthDate: birthDate,
		createdAt: time.Now(),
	}, nil
}


type Admin struct {
	email string
	password string
	User
}

func NewAdmin(email string, password string) Admin {
	return Admin{
		email: email,
		password: password,
		User: User{
			firstName: "Default",
			lastName: "Default",
			birthDate: "N/A",
			createdAt: time.Now(),
		},
	}
}
