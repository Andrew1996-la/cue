package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
)

func (r *UserRepository) GetUsers(
	ctx context.Context,
	limit int,
	offset int,
) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OperationTimeout())
	defer cancel()

	query := `
		SELECT id, version, full_name, phone_number
		FROM cue.users
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to select users: %w", err)
	}
	defer rows.Close()

	// data from db
	userModels := make([]userModel, 0, limit)

	for rows.Next() {
		var userModel userModel

		err := rows.Scan(
			&userModel.ID,
			&userModel.Version,
			&userModel.FullName,
			&userModel.PhoneNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan users: %w", err)
		}

		userModels = append(userModels, userModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user rows: %w", err)
	}

	// transform models to domain
	response := userModelsToDomains(userModels)

	return response, nil
}
