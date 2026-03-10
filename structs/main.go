package main

import (
	"fmt"

	"schodev.it/structs/admin"
	"schodev.it/structs/user"
)

func main() {
	firstName := getUserData("Enter first name: ")
	lastName := getUserData("Enter last name: ")
	birthdate := getUserData("Enter birthdate (MM/DD/YYYY): ")

	// ... do something awesome with that gathered data!
	admin := admin.New("jane@example.com")
	fmt.Println("Admin email:", admin.Email)
	fmt.Println("Admin fullname:", admin.Fullname())

	user := user.New(firstName, lastName, birthdate)

	fmt.Println("1.", user.Fullname(), user.Birthdate)
	user.ClearFullname()

	fmt.Println("2.", user.Fullname(), user.Birthdate)
}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}
