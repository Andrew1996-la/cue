package users_transport_http

import (
	"net/http"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
	core_logger "github.com/Andrew1996-la/cue/interanl/core/logger"
	core_http_request "github.com/Andrew1996-la/cue/interanl/core/transport/http/request"
	core_http_response "github.com/Andrew1996-la/cue/interanl/core/transport/http/response"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+"`
}

type CreateUserResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

func (h *UserHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPHandlerResponse(logger, rw)

	var user CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &user); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode or validate create user request")
		return
	}

	userDomain, err := h.userService.CreateUser(ctx, domainFromDto(user))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	response := dtoFromDomain(userDomain)

	responseHandler.JSONResponse(response, http.StatusCreated)
} 

// создает сущность сервисного слоя из данных полученных на транспортном слое
func domainFromDto(dto CreateUserRequest) domain.User {
	return domain.NewUserUninitialized(dto.FullName, dto.PhoneNumber)
}

// преобразовывает доменную сущность в dto для ответа
func dtoFromDomain(domain domain.User) CreateUserResponse {
	return CreateUserResponse{
		ID:          domain.ID,
		Version:     domain.Version,
		FullName:    domain.FullName,
		PhoneNumber: domain.PhoneNumber,
	}
}
