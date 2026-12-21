package users_transport_http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_errors "github.com/Viperesss/todo-backend-app/internal/core/errors"
	users_transport_http "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http"
	users_transport_http_mock "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	tests := []struct {
		name string

		userId         string
		expectedUserID int

		wantServiceUser domain.User
		wantServiceErr  error

		wantStatusCode int
		wantResponse   users_transport_http.GetUserResponse

		wantErrorMessage string
		wantServiceCall  bool
	}{
		{
			name: "service error 'internal err'",

			userId:         validUserId,
			expectedUserID: 12,

			wantServiceErr: serviceErr,

			wantStatusCode: http.StatusInternalServerError,

			wantErrorMessage: "failed to get user",
			wantServiceCall:  true,
		},
		{
			name: "service error 'not found'",

			userId:         validUserId,
			expectedUserID: 12,

			wantServiceErr: core_errors.ErrNotFound,

			wantStatusCode:   http.StatusNotFound,
			wantErrorMessage: "failed to get user",

			wantServiceCall: true,
		},
		{
			name: "invalid user id",

			userId: invalidUserId,

			wantStatusCode: http.StatusBadRequest,

			wantErrorMessage: "couldn't get user id from path value",
		},
		{
			name: "success",

			userId:         validUserId,
			expectedUserID: 12,

			wantServiceUser: validServiceUser,

			wantStatusCode: http.StatusOK,
			wantResponse:   users_transport_http.GetUserResponse(validRespDTO),

			wantServiceCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newGetUserRequest(t, tt.userId)
			w := httptest.NewRecorder()

			service := users_transport_http_mock.NewMockUsersService(t)
			handler := users_transport_http.NewHandler(service)

			if tt.wantServiceCall {
				service.EXPECT().
					GetUser(r.Context(), tt.expectedUserID).
					Return(tt.wantServiceUser, tt.wantServiceErr).
					Once()
			}

			handler.GetUser(w, r)
			require.Equal(t, tt.wantStatusCode, w.Code)
			require.Equal(t, JSONContentType, w.Header().Get("Content-Type"))

			if w.Code == http.StatusOK {
				var got users_transport_http.GetUserResponse

				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				require.Equal(t, tt.wantResponse, got)
			} else {
				var got map[string]string

				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				require.Equal(t, tt.wantErrorMessage, got["message"])
				require.NotEmpty(t, got["error"])
			}

			if !tt.wantServiceCall {
				service.AssertNotCalled(t, "GetUser", mock.Anything, mock.Anything)
			}
		})
	}
}

func newGetUserRequest(t *testing.T, id string) *http.Request {
	t.Helper()

	url, err := url.JoinPath("/users", id)
	require.NoError(t, err)

	request := reqWithLogAndCtx(http.MethodGet, url, nil)
	request.SetPathValue("id", id)

	return request
}
