package users_transport_http_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_logger "github.com/Viperesss/todo-backend-app/internal/core/logger"
	users_transport_http "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http"
	users_transport_http_mock "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func Ptr[T any](v T) *T {
	return &v
}

const JSONContentType = "application/json"

func TestCreateUser(t *testing.T) {
	serviceErr := errors.New("service returned error")
	expectedUser := domain.NewUserUninitialized("Жмышенко Валерий Альбертович", Ptr("+12223334455"))
	validBody := `{
				"full_name": "Жмышенко Валерий Альбертович",
        		"phone_number": "+12223334455"
			}`

	validServiceUser := domain.User{
		ID:          1,
		Version:     1,
		FullName:    "Жмышенко Валерий Альбертович",
		PhoneNumber: Ptr("+12223334455"),
	}

	validRespDTO := users_transport_http.CreateUserResponse{
		ID:          1,
		Version:     1,
		FullName:    "Жмышенко Валерий Альбертович",
		PhoneNumber: Ptr("+12223334455"),
	}

	tests := []struct {
		name string

		method string
		path   string
		body   string

		wantServiceCall     bool
		expectedUserService domain.User
		serviceUser         domain.User
		serviceErr          error

		wantStatusCode   int
		wantContentType  string
		wantSuccessResp  users_transport_http.CreateUserResponse
		wantErrorMessage string
	}{
		{
			name: "ValidateRequest error",

			method: http.MethodPost,
			path:   "/users",
			body: `{
				"full_name": "Я",
        		"phone_number": "12"
			}`,

			wantStatusCode:   http.StatusBadRequest,
			wantContentType:  JSONContentType,
			wantErrorMessage: "failed to decode and validate HTTP request",
		},
		{
			name: "DecodeRequest error",

			method: http.MethodPost,
			path:   "/users",
			body: `{
				"full_name": "Жмышенко Валерий Альбертович",
        		"phone_number": "+12223334455"
			`,

			wantStatusCode:   http.StatusBadRequest,
			wantContentType:  JSONContentType,
			wantErrorMessage: "failed to decode and validate HTTP request",
		},
		{
			name: "success",

			method: http.MethodPost,
			path:   "/users",
			body:   validBody,

			expectedUserService: expectedUser,
			serviceUser:         validServiceUser,

			wantStatusCode:  http.StatusCreated,
			wantContentType: JSONContentType,
			wantSuccessResp: validRespDTO,

			wantServiceCall: true,
		},
		{
			name: "service returned error",

			method: http.MethodPost,
			path:   "/users",
			body:   validBody,

			expectedUserService: expectedUser,
			serviceErr:          serviceErr,

			wantStatusCode:   http.StatusInternalServerError,
			wantContentType:  JSONContentType,
			wantErrorMessage: "failed to create user",

			wantServiceCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// в запрос зашивается логгер на уровне middlware, нужна заглушка
			r := newTestRequest(tt.method, tt.path, tt.body)
			w := httptest.NewRecorder()

			service := users_transport_http_mock.NewMockUsersService(t)
			handler := users_transport_http.NewHandler(service)

			if tt.wantServiceCall {
				service.
					EXPECT().
					CreateUser(r.Context(), tt.expectedUserService).
					Return(tt.serviceUser, tt.serviceErr).
					Once()
			}

			handler.CreateUser(w, r)

			require.Equal(t, tt.wantStatusCode, w.Code)
			require.Equal(t, tt.wantContentType, w.Header().Get("Content-Type"))

			if tt.wantErrorMessage != "" {
				var got map[string]string

				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				require.Equal(t, tt.wantErrorMessage, got["message"])
				require.NotEmpty(t, got["error"])

			} else {
				var got users_transport_http.CreateUserResponse

				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				require.Equal(t, tt.wantSuccessResp, got)
			}

			if !tt.wantServiceCall {
				service.AssertNotCalled(t, "CreateUser", mock.Anything, mock.Anything)
			}
		})
	}

}

func newTestRequest(method, url, body string) *http.Request {
	r := httptest.NewRequest(method, url, strings.NewReader(body))

	logger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := context.WithValue(r.Context(), "log", logger)

	return r.WithContext(ctx)
}
