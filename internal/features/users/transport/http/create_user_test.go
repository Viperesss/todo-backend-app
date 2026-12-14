package users_transport_http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	users_transport_http "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http"
	users_transport_http_mock "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Ptr[T any](v T) *T {
	return &v
}

func TestCreateUser(t *testing.T) {
	expectedUser := domain.NewUserUninitialized("Жмышенко Валерий Альбертович", Ptr("+12223334455"))
	validReq := `{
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

		method  string
		path    string
		request string

		wantStatusCode int

		expectedUserService domain.User

		serviceUser domain.User
		serviceErr  error

		wantRespDTO users_transport_http.CreateUserResponse

		wantServiceCall bool
	}{
		{
			name: "success",

			method:  http.MethodPost,
			path:    "/users",
			request: validReq,

			wantStatusCode: http.StatusCreated,

			expectedUserService: expectedUser,

			serviceUser: validServiceUser,

			wantRespDTO: validRespDTO,

			wantServiceCall: true,
		},
		{
			name: "service returned error",

			method:  http.MethodPost,
			path:    "/users",
			request: validReq,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(
				tt.method,
				tt.path,
				strings.NewReader(tt.request),
			)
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

			var got users_transport_http.CreateUserResponse

			err := json.Unmarshal(w.Body.Bytes(), &got)
			require.NoError(t, err)

			require.Equal(t, tt.wantRespDTO, got)

			if !tt.wantServiceCall {
				service.AssertNotCalled(t, "CreateUser", mock.Anything, mock.Anything)
			}
		})
	}

}

// func (h *HttpHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
// 	ctx := r.Context()
// 	log := core_logger.FromContext(ctx)
// 	responseHandler := core_http_response.NewHTTPresponseHandler(log, w)

// 	log.Debug("invoke CreateUser handler")

// 	var requestDTO CreateUserRequest
// 	if err := core_http_request.DecodeAndValidateRequest(r, &requestDTO); err != nil {
// 		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
// 		return
// 	}

// 	userDomain := domainFromReqDTO(requestDTO)

// 	newUserDomain, err := h.usersService.CreateUser(ctx, userDomain)
// 	if err != nil {
// 		responseHandler.ErrorResponse(err, "failed to create user")
// 		return
// 	}

// 	responseDTO := CreateUserResponse(userDTOFromDomain(newUserDomain))

// 	responseHandler.JSONResponse(responseDTO, http.StatusCreated)
// }
