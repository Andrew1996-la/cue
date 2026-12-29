package users_transport_http

import (
	"github.com/Andrew1996-la/cue/interanl/core/domain"
)

type UserDTOResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

// преобразовывает доменную сущность в dto для ответа
func userDTOFromDomain(domain domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          domain.ID,
		Version:     domain.Version,
		FullName:    domain.FullName,
		PhoneNumber: domain.PhoneNumber,
	}
}

func usersDTOFromDomains(userDomains []domain.User) []UserDTOResponse {
	dtoUsers := make([]UserDTOResponse, len(userDomains))

	for idx, userDomain := range userDomains {
		dtoUsers[idx] = userDTOFromDomain(userDomain)
	}

	return dtoUsers
}
