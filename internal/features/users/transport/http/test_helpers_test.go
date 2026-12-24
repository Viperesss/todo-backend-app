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

const (
	validUserID     = "12"
	invalidUserID   = "www"
	contentTypeJSON = "application/json"
	basePath        = "/users"
)

var serviceErr = errors.New("service returned error")

var expectedUser = domain.NewUserUninitialized("Жмышенко Валерий Альбертович", ptr("+12223334455"))

var validBody = `{
				"full_name": "Жмышенко Валерий Альбертович",
        		"phone_number": "+12223334455"
			}`

var validServiceUser = domain.User{
	ID:          12,
	Version:     1,
	FullName:    "Жмышенко Валерий Альбертович",
	PhoneNumber: ptr("+12223334455"),
}

var validRespDTO = users_transport_http.UserDTOResponse{
	ID:          12,
	Version:     1,
	FullName:    "Жмышенко Валерий Альбертович",
	PhoneNumber: ptr("+12223334455"),
}

var validUserPatch = domain.UserPatch{
	FullName: domain.Nullable[string]{
		Value: ptr("Жмышенко Валерий Альбертович"),
		Set:   true,
	},
	PhoneNumber: domain.Nullable[string]{
		Value: ptr("+12223334455"),
		Set:   true,
	},
}

func reqWithLogAndCtx(method, url string, body io.Reader) *http.Request {
	request := httptest.NewRequest(method, url, body)

	logger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := context.WithValue(request.Context(), "log", logger)

	return request.WithContext(ctx)
}

func ptr[T any](v T) *T {
	return &v
}
