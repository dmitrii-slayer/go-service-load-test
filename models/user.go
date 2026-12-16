package models

import (
	"errors"
	"regexp"
	"strings"
)

// User описывает пользователя сервиса.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[a-zA-Z]{2,}$`)

// Validate проверяет обязательные поля и формат почты.
func (u *User) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)

	if u.Name == "" {
		return errors.New("name is required")
	}
	if u.Email == "" {
		return errors.New("email is required")
	}
	if !emailRe.MatchString(u.Email) {
		return errors.New("email format is invalid")
	}
	return nil
}
