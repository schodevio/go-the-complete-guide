package admin

import (
	"schodev.it/structs/user"
)

type Admin struct {
	Email string
	user.User
}

func New(email string) *Admin {
	return &Admin{
		Email: email,
		User: user.User{
			FirstName: "Admin",
			LastName:  "User",
			Birthdate: "01/01/1970",
		},
	}
}
