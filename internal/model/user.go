package model

import "time"

type User struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	BirthDate *time.Time `json:"birthDate,omitempty"`
	Password  string     `json:"-"`
	Address   string     `json:"address"`
}
