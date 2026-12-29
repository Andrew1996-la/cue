package users_transport_http

import (
	"context"
	"net/http"

	"github.com/Andrew1996-la/cue/interanl/core/domain"
	core_http_server "github.com/Andrew1996-la/cue/interanl/core/transport/http/server"
)

type UserHTTPHandler struct {
	userService UserService
}

type UserService interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error)
	GetUser(ctx context.Context, id int) (domain.User, error)
	DeleteUser(ctx context.Context, id int) error
}

func NewUserHTTPHandler(userService UserService) *UserHTTPHandler {
	return &UserHTTPHandler{
		userService: userService,
	}
}

// метод для возвращения роутов фичи users для дальнейшей регистрации
func (h *UserHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetUsers,
		},
		{
			Method: http.MethodGet,
			Path: "/users/{id}",
			Handler: h.GetUser,
		},
		{
			Method: http.MethodDelete,
			Path: "/users/{id}",
			Handler: h.DeleteUser,
		},
	}
}
