package users_transport_http

import (
	"net/http"

	core_logger "github.com/Andrew1996-la/cue/interanl/core/logger"
	core_http_response "github.com/Andrew1996-la/cue/interanl/core/transport/http/response"
	core_http_utils "github.com/Andrew1996-la/cue/interanl/core/transport/http/utils"
)

func (h *UserHTTPHandler) DeleteUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPHandlerResponse(logger, rw)

	userID, err := core_http_utils.GetIntPathParam(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get pathParam")
		return
	}

	err = h.userService.DeleteUser(ctx, userID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to delete user")
		return
	}

	responseHandler.NoContentResponse()
}
