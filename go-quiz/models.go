package main

import "fmt"

// User represents a quiz participant with authentication and score data.
type User struct {
	Name     string
	Password string
	Points   int
}

func (u *User) String() string {
	return fmt.Sprintf("User %s has %d points", u.Name, u.Points)
}

// Question holds a single trivia question with its answers.
type Question struct {
	Question         string
	CorrectAnswer    string
	IncorrectAnswers []string
}
