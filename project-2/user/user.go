package user

import (
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	createdAt time.Time
}
type Admin struct {
	username string
	password string
	User   
}

func New(fName string, lName string) *User {
	return &User{firstName: fName, lastName: lName, createdAt: time.Now()}
}
func NewAdmin(firstName, lastName, username, password string) *Admin {
	return &Admin{
		username: username,
		password: password,
		User:     User{firstName: firstName, lastName: lastName, createdAt: time.Now()},
	}
}

func (u *User) Output() {
	fmt.Println(u.firstName, u.lastName)
	fmt.Println(u.createdAt)

}
