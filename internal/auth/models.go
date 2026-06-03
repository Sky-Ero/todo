package auth

import (
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"
)

type User struct {
	ID           int64     `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

func NewUser(name, email, passwordHash string) (*User, error) {
	if utf8.RuneCountInString(name) < 3 || utf8.RuneCountInString(name) > 50 {
		return nil, fmt.Errorf("%w: name must be between 3 and 50 characters", ErrInvalidName)
	}
	if !isValidEmail(email) {
		return nil, fmt.Errorf("%w: email must be a valid format", ErrInvalidEmail)
	}
	return &User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}, nil
}

func isValidEmail(email string) bool {
	// Simple regex for email validation
	const emailRegex = `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(emailRegex).MatchString(email)
}
