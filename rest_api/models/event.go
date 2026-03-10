package models

import (
	"time"

	"schodev.it/rest-api/db"
)

type Event struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	DateTime    time.Time `json:"date_time" binding:"required"`
	UserID      int64     `json:"user_id"`
}

func (e *Event) Save() error {
	sql := `
	INSERT INTO events (name, description, location, date_time, user_id)
	VALUES (?, ?, ?, ?, ?)
	`

	query, err := db.DB.Prepare(sql)
	if err != nil {
		return err
	}

	defer query.Close()

	result, err := query.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	e.ID = id
	return nil
}

func GetAllEvents() ([]Event, error) {
	sql := `SELECT * FROM events`

	rows, err := db.DB.Query(sql)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var events []Event

	for rows.Next() {
		var event Event

		err := rows.Scan(
			&event.ID,
			&event.Name,
			&event.Description,
			&event.Location,
			&event.DateTime,
			&event.UserID,
		)

		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	return events, nil
}

func GetEventByID(id string) (*Event, error) {
	sql := `SELECT * FROM events WHERE id = ?`

	row := db.DB.QueryRow(sql, id)
	var event Event

	err := row.Scan(
		&event.ID,
		&event.Name,
		&event.Description,
		&event.Location,
		&event.DateTime,
		&event.UserID,
	)

	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (e *Event) Update() error {
	sql := `
	UPDATE events
	SET name = ?, description = ?, location = ?, date_time = ?, user_id = ?
	WHERE id = ?;
	`

	query, err := db.DB.Prepare(sql)
	if err != nil {
		return err
	}

	defer query.Close()

	_, err = query.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID, e.ID)
	return err
}

func (e *Event) Destroy() error {
	sql := `DELETE FROM events WHERE id = ?`

	query, err := db.DB.Prepare(sql)
	if err != nil {
		return err
	}

	defer query.Close()

	_, err = query.Exec(e.ID)
	return err
}

func (e *Event) RegisterUser(userID int64) error {
	sql := `INSERT INTO registrations (event_id, user_id) VALUES (?, ?)`

	query, err := db.DB.Prepare(sql)
	if err != nil {
		return err
	}

	defer query.Close()

	_, err = query.Exec(e.ID, userID)
	return err
}

func (e *Event) UnregisterUser(userID int64) error {
	sql := `DELETE FROM registrations WHERE event_id = ? AND user_id = ?`

	query, err := db.DB.Prepare(sql)
	if err != nil {
		return err
	}

	defer query.Close()

	_, err = query.Exec(e.ID, userID)
	return err
}
