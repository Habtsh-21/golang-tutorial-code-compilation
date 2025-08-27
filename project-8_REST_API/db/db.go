package db

import (
	"database/sql"
	"fmt"
	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "api.db")

	if err != nil {
		fmt.Println(err)
		panic("couldn't connect to the db ")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	CreateTable()
}

func CreateTable() {
	createUserTable := `
	 CREATE TABLE IF NOT EXISTS users(
	 userId INTEGER PRIMARY KEY AUTOINCREMENT,
	 email TEXT NOT NULL UNIQUE,
	 password TEXT NOT NULL
	 
	 )
	 `
	_, err := DB.Exec(createUserTable)
	if err != nil {
		fmt.Println(err)
		panic("couldn't create an users table")
	}

	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
	 id  INTEGER PRIMARY KEY AUTOINCREMENT,
	 name   TEXT NOT NULL,
     description  TEXT NOT NULL,
     location  TEXT NOT NULL,
     date   DATETIME NOT NULL,
     userId  INTEGER,
	 FOREIGN KEY (userId) REFERENCES users(userId)	 
)
	`

	_, err = DB.Exec(createEventsTable)
	if err != nil {
		fmt.Println(err)

		panic("couldn't create an event table")
	}

	createRegisterTable := `
	CREATE TABLE IF NOT EXISTS register (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	eventId INTEGER,
	userId INTEGER,
	FOREIGN KEY(eventId) REFERENCES  events(id),
	FOREIGN KEY(userId) REFERENCES  users(userId)

	)
	`
	_, err = DB.Exec(createRegisterTable)
	if err != nil {
		fmt.Println(err)

		panic("couldn't create an registration table")
	}

}
