package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
	core_errors "github.com/Andrew1996-la/cue/interanl/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OperationTimeout())
	defer cancel()

	query := `
		SELECT id, version, full_name, phone_number
		FROM cue.users
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var userModel userModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	)
	
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, fmt.Errorf(
			"user with id %d not found: %w",
			id,
			core_errors.ErrNotFound,
		)
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}

	userDomain := userModelToDomain(userModel)

	return userDomain, nil
}
