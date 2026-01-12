package repository

import (
	"context"

	"gin-app/internal/dto"
	"gin-app/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	Pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{Pool: pool}
}

func (r *UserRepository) CreateUser(ctx context.Context, req dto.CreateUserRequest) (model.User, error) {
	var user model.User

	err := r.Pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password, birthdate, address)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, name, email, birthdate, address
	`,
		req.Name,
		req.Email,
		req.Password,
		req.BirthDate,
		req.Address,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.BirthDate,
		&user.Address,
	)

	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *UserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, name, email, birthdate, address
		FROM users
		ORDER BY id
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []model.User{}

	for rows.Next() {
		var u model.User

		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.BirthDate,
			&u.Address,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
