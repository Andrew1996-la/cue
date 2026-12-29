package core_http_utils

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/Andrew1996-la/cue/interanl/core/errors"
)

func GetIntPathParam(r *http.Request, key string) (int, error) {
	pathParam := r.PathValue(key)
	if pathParam == "" {
		return 0, fmt.Errorf(
			"no key=%s in path: %w",
			key,
			core_errors.ErrInvalidArgument,
		)
	}

	val, err := strconv.Atoi(pathParam)

	if err != nil {
		return 0, fmt.Errorf(
			"path parameter %q with value %q is not a valid integer: %v: %w",
			key,
			pathParam,
			err, 
			core_errors.ErrInvalidArgument,
		)
	}

	return val, nil
}
