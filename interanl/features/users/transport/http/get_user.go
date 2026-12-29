package users_transport_http

import (
	"net/http"

	core_logger "github.com/Andrew1996-la/cue/interanl/core/logger"
	core_http_response "github.com/Andrew1996-la/cue/interanl/core/transport/http/response"
	core_http_utils "github.com/Andrew1996-la/cue/interanl/core/transport/http/utils"
)

type GetUserResponse UserDTOResponse

func (h *UserHTTPHandler) GetUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPHandlerResponse(logger, rw)

	userId, err := core_http_utils.GetIntPathParam(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get pathParam")
		return
	}
 
	domainUser, err := h.userService.GetUser(ctx, userId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	response := GetUserResponse(userDTOFromDomain(domainUser))

	responseHandler.JSONResponse(response, http.StatusOK)
}
