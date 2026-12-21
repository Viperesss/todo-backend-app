package users_transport_http_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_logger "github.com/Viperesss/todo-backend-app/internal/core/logger"
	users_transport_http "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http"
	"go.uber.org/zap"
)

const JSONContentType = "application/json"

var validUserId = "12"
var invalidUserId = "www"

var serviceErr = errors.New("service returned error")

var expectedUser = domain.NewUserUninitialized("Жмышенко Валерий Альбертович", Ptr("+12223334455"))

var validBody = `{
				"full_name": "Жмышенко Валерий Альбертович",
        		"phone_number": "+12223334455"
			}`

var validServiceUser = domain.User{
	ID:          1,
	Version:     1,
	FullName:    "Жмышенко Валерий Альбертович",
	PhoneNumber: Ptr("+12223334455"),
}

var validRespDTO = users_transport_http.UserDTOResponse{
	ID:          1,
	Version:     1,
	FullName:    "Жмышенко Валерий Альбертович",
	PhoneNumber: Ptr("+12223334455"),
}

func reqWithLogAndCtx(method, url string, body io.Reader) *http.Request {
	request := httptest.NewRequest(method, url, body)

	logger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := context.WithValue(request.Context(), "log", logger)

	return request.WithContext(ctx)
}
