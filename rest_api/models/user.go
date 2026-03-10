package models

import (
	"errors"

	"schodev.it/rest-api/db"
	"schodev.it/rest-api/utils"
)

type User struct {
	ID       int64  `json:"id"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (u *User) Save() error {
	sql := `
	INSERT INTO users (email, password)
	VALUES (?, ?)
	`

	query, err := db.DB.Prepare(sql)
	if err != nil {
		return err
	}

	defer query.Close()

	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}

	result, err := query.Exec(u.Email, hashedPassword)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	u.ID = id
	return nil
}

func (u *User) GetByEmail(email string) (*User, error) {
	sql := `
	SELECT id, email, password
	FROM users
	WHERE email = ?
	`

	row := db.DB.QueryRow(sql, email)
	var user User

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *User) ValidateCredentials() error {
	query := "SELECT id, password FROM users WHERE email = ?"
	row := db.DB.QueryRow(query, u.Email)

	var storedPassword string

	err := row.Scan(&u.ID, &storedPassword)
	if err != nil {
		return err
	}

	if !utils.CheckPasswordHash(u.Password, storedPassword) {
		return errors.New("Invalid credentials")
	}

	return nil
}
