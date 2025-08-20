package main

import (
	"fmt"

	"example.com/project-2/user"
)

func main() {
	fName := inputValue("First Name: ")
	lName := inputValue("Last Name: ")

	var admin *user.Admin
	admin = user.NewAdmin(fName,lName,"admin121","1234")

	admin.Output()

}

func inputValue(prompt string) string {
	var value string
	fmt.Print(prompt)
	fmt.Scanln(&value)
	return value
}
