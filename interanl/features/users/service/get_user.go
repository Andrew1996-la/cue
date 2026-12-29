package user_service

import (
	"context"
	"fmt"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
	core_errors "github.com/Andrew1996-la/cue/interanl/core/errors"
)

func (s *UserService) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	if id <= 0 {
		return domain.User{}, fmt.Errorf(
			"user id must be more then 0: %w",
			core_errors.ErrInvalidArgument,
		)
	} 

	domainUser, err := s.userRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user from repository: %w", err)
	}

	return domainUser, nil
}
