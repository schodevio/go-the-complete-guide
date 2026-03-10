package user

type User struct {
	FirstName string
	LastName  string
	Birthdate string
}

func New(firstName, lastName, birthdate string) *User {
	return &User{
		FirstName: firstName,
		LastName:  lastName,
		Birthdate: birthdate,
	}
}

func (user *User) Fullname() string {
	return user.FirstName + " " + user.LastName
}

func (user *User) ClearFullname() {
	user.FirstName = ""
	user.LastName = ""
}
