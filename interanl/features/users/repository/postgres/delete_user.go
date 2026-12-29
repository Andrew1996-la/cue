package users_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/Andrew1996-la/cue/interanl/core/errors"
)

func (r *UserRepository) DeleteUser(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OperationTimeout())
	defer cancel()

	query := `
		DELETE FROM cue.users
		WHERE id = $1
	`
	comTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if comTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"not found user by id=%d:   %w",
			id,
			core_errors.ErrNotFound,
		)
	}

	return nil
}
