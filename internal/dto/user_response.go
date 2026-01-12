package dto

type UserResponse struct {
	ID        int64
	Name      string  `json:"name" binding:"required"`
	Email     string  `json:"email" binding:"required,email"`
	Password  string  `json:"password" binding:"required,min=8"`
	BirthDate *string `json:"birthDate,omitempty"`
	Address   string  `json:"address"`
}
