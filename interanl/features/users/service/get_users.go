package user_service

import (
	"context"
	"fmt"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
	core_errors "github.com/Andrew1996-la/cue/interanl/core/errors"
)

func (s *UserService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	// set default value
	defaultLimit := 20
	defaultOffset := 0

	if limit == nil {
		limit = &defaultLimit
	}

	if offset == nil {
		offset = &defaultOffset
	}

	// check limit and offset
	if *limit < 1 || *limit > 100 {
		return []domain.User{}, fmt.Errorf(
			"limit must be between 1 and 100, got %d: %w",
			*limit,
			core_errors.ErrInvalidArgument,
		)
	}

	if *offset < 0 {
		return []domain.User{}, fmt.Errorf(
			"offset must be more then 0: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	// invoke repo
	users, err := s.userRepository.GetUsers(ctx, *limit, *offset)
	if err != nil {
		return nil, fmt.Errorf("get users from repository: %w", err)
	}

	return users, nil
}
