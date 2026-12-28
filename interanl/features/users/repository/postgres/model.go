package users_postgres_repository

import "github.com/Andrew1996-la/cue/interanl/core/domain"

type userModel struct {
	ID          int     `db:"id"`
	Version     int     `db:"version"`
	FullName    string  `db:"full_name"`
	PhoneNumber *string `db:"phone_number"`
}

func userModelToDomain(userModel userModel) domain.User {
	return domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.FullName,
		userModel.PhoneNumber,
	)
}

func userModelsToDomains(userModels []userModel) []domain.User {
	userDomains := make([]domain.User, len(userModels))

	for idx, userModel := range userModels {
		userDomains[idx] = userModelToDomain(userModel)
	}

	return userDomains
}