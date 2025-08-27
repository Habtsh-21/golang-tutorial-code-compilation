package models

import (
	"example.com/rest_api/db"
)


type Event struct {
	Id          int64
	Name        string
	Description string
	Location    string
	Date        string
	UserId      int64                                        
}

func (E *Event) Save() error {
	query := `
  INSERT INTO events(name,description,location,date,userId) VALUES (?,?,?,?,?) 
  `
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	result, err := stmt.Exec(E.Name, E.Description, E.Location, E.Date, E.UserId)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	E.Id = id
	return err
}

func GetAllEvents() ([]Event, error) {
	query := `SELECT * FROM events`
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var event Event
		err := rows.Scan(&event.Id, &event.Name, &event.Description, &event.Location, &event.Date, &event.UserId)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
}

func GetEventById(id int64) (*Event, error) {
	query := ` SELECT * FROM events WHERE id = ?`
	row := db.DB.QueryRow(query, id)
	var event Event
	err := row.Scan(&event.Id, &event.Name, &event.Description, &event.Location, &event.Date, &event.UserId)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (E Event) UpdateEvent(id int64) error {
	query := `
  UPDATE  events
  SET name = ?,description = ?,location = ?,date = ?
  WHERE  id = ? 
  `
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	_, err = stmt.Exec(E.Name, E.Description, E.Location, E.Date, E.Id)

	return err
}

func DeleteEvent(id int64) error {
	query := `
  DELETE FROM  events
  WHERE  id = ? 
  `
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}
	_, err = stmt.Exec(id)
	return err
}

func (E *Event) Register(userId int64) error {
	query := `
INSERT INTO register(eventId,userId) VALUES(?,?) 
`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	_, err = stmt.Exec(E.Id, userId)

	if err != nil {
		return err
	}

	return nil

}

func (E *Event) CancelRegistration(userId int64) error {
	query := `
DELETE FROM register WHERE eventId = ? AND userId = ? 
`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	_, err = stmt.Exec(E.Id, userId)

	if err != nil {
		return err
	}

	return nil

}
