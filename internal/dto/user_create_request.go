package dto

import "time"

type CreateUserRequest struct {
	Name      string     `json:"name" binding:"required,min=1"`
	Email     string     `json:"email" binding:"required,email"`
	Password  string     `json:"password" binding:"required,min=8"`
	BirthDate *time.Time `json:"birthdate"`
	Address   string     `json:"address"`
}
