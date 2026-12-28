package users_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/Andrew1996-la/cue/interanl/core/logger"
	core_http_response "github.com/Andrew1996-la/cue/interanl/core/transport/http/response"
	core_http_utils "github.com/Andrew1996-la/cue/interanl/core/transport/http/utils"
)

type GetUsersResponse []UserDTOResponse

func (h *UserHTTPHandler) GetUsers(
	rw http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPHandlerResponse(logger, rw)

	limit, offset, err := getOffsetLimitQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get limit/offset query params")
		return
	}

	userDomains, err := h.userService.GetUsers(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get users")
		return
	}

	response := GetUsersResponse(usersDTOFromDomains(userDomains)) 

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getOffsetLimitQueryParams(
	r *http.Request,
) (*int, *int, error) {
	offset, err := core_http_utils.GetIntQueryParams(r, "offset")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	limit, err := core_http_utils.GetIntQueryParams(r, "limit")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	return limit, offset, nil
}
