package main

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

const dbFile = "quiz_database.db"

var errUserNotFound = errors.New("user does not exist")
var errWrongPassword = errors.New("wrong password")

func openDB() (*sql.DB, error) {
	return sql.Open("sqlite", dbFile)
}

func createDatabase() error {
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		user_name VARCHAR(50) PRIMARY KEY,
		password  VARCHAR(50) NOT NULL,
		points    INTEGER     NOT NULL
	)`)
	return err
}

func createUser(name, password string) error {
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(
		`INSERT INTO users(user_name, password, points) VALUES(?, ?, ?)`,
		name, password, 135,
	)
	return err
}

func getUser(name, password string) (*User, error) {
	db, err := openDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var u User
	var storedPassword string
	row := db.QueryRow(`SELECT user_name, password, points FROM users WHERE user_name = ?`, name)
	err = row.Scan(&u.Name, &storedPassword, &u.Points)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if storedPassword != password {
		return nil, errWrongPassword
	}
	u.Password = storedPassword
	return &u, nil
}

func updateUser(user *User) error {
	db, err := openDB()
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(
		`UPDATE users SET points = ? WHERE user_name = ?`,
		user.Points, user.Name,
	)
	return err
}
