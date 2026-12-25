package core_http_request

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_errors "github.com/Andrew1996-la/cue/interanl/core/errors"
	"github.com/go-playground/validator/v10"
)

// Инициализация валидатора
var requestValidator = validator.New(validator.WithRequiredStructEnabled())

/*
request - принимает входящий запрос для декодирования и валидации
dest - структура в которую необходимо декодировать
*/
func DecodeAndValidateRequest(request *http.Request, dest any) error {
	if err := json.NewDecoder(request.Body).Decode(dest); err != nil {
		return fmt.Errorf("decode http request: %v:%w", err, core_errors.ErrInvalidArgument)
	}

	if err := requestValidator.Struct(dest); err != nil {
		return fmt.Errorf("validate http request: %v:% w", err, core_errors.ErrInvalidArgument)
	}

	return nil
}
