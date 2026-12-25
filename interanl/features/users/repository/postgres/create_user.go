package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
)

func (r *UserRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OperationTimeout())
	defer cancel()

	query := `
		INSERT INTO cue.users(full_name, phone_number)
		VALUES($1, $2)
		RETURNING id, version, full_name, phone_number
	`

	row := r.pool.QueryRow(ctx, query, user.FullName, user.PhoneNumber)

	var userModel userModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	); err != nil {
		return domain.User{}, fmt.Errorf("scan model: %w", err) 
	}

	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.FullName,
		userModel.PhoneNumber,
	)
	
	return userDomain, nil
}
