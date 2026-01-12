package mapper

import (
	"gin-app/internal/dto"
	"gin-app/internal/model"
)

func ToUserReponse(user model.User) dto.UserResponse {
	resp := dto.UserResponse{
		ID:      user.ID,
		Name:    user.Name,
		Email:   user.Email,
		Address: user.Address,
	}

	if user.BirthDate != nil {
		s := user.BirthDate.Format("2006-01-02")
		resp.BirthDate = &s
	}

	return resp
}
