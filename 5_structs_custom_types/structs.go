package main

import (
	"fmt"

	"example.com/structs/user"
)



func main() {
	firstName := getUserData("Please enter your first name: ")
	lastName := getUserData("Please enter your last name: ")
	birthDate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	// var appUser *user.User
	appUser, err := user.NewUser(
		firstName,
		lastName,
		birthDate,
	)
	if err != nil {
		return
	}

	// ... do something awesome with that gathered data!

	fmt.Println(firstName, lastName, birthDate)
	fmt.Println("")
	appUser.OutputUserDetails()
	fmt.Println((""))
	appUser.ClearUsername()
	appUser.OutputUserDetails()
}



func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scan(&value)
	return value
}
