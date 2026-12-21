package users_transport_http_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	core_errors "github.com/Viperesss/todo-backend-app/internal/core/errors"
	users_transport_http "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http"
	users_transport_http_mock "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDeleteUser(t *testing.T) {
	tests := []struct {
		name string

		userID         string
		expectedUserID int

		serviceErr error

		wantStatusCode int

		wantErrorMessage string
		wantServiceCall  bool
	}{
		{
			name: "service error 'internal err'",

			userID:         validUserID,
			expectedUserID: 12,

			serviceErr: errors.New("some service error"),

			wantStatusCode: http.StatusInternalServerError,

			wantErrorMessage: "failed to delete user",
			wantServiceCall:  true,
		},
		{
			name: "service error 'not found'",

			userID:         validUserID,
			expectedUserID: 12,

			serviceErr: core_errors.ErrNotFound,

			wantStatusCode: http.StatusNotFound,

			wantErrorMessage: "failed to delete user",
			wantServiceCall:  true,
		},
		{
			name: "invalid user id",

			userID: invalidUserID,

			wantStatusCode: http.StatusBadRequest,

			wantErrorMessage: "couldn't get user id from path value",
		},
		{
			name: "success",

			userID:         validUserID,
			expectedUserID: 12,

			wantStatusCode: http.StatusNoContent,

			wantServiceCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newDeleteTestRequest(t, tt.userID)
			w := httptest.NewRecorder()

			service := users_transport_http_mock.NewMockUsersService(t)
			handler := users_transport_http.NewHandler(service)

			if tt.wantServiceCall {
				service.EXPECT().
					DeleteUser(r.Context(), tt.expectedUserID).
					Return(tt.serviceErr).
					Once()
			}

			handler.DeleteUser(w, r)

			require.Equal(t, tt.wantStatusCode, w.Code)

			if tt.wantStatusCode != http.StatusNoContent {
				var errDTO map[string]string

				err := json.NewDecoder(w.Body).Decode(&errDTO)
				require.NoError(t, err)

				assert.Equal(t, сontentTypeJSON, w.Header().Get("Content-Type"))

				require.Equal(t, tt.wantErrorMessage, errDTO["message"])
				require.NotEmpty(t, errDTO["error"])
			} else {
				require.Empty(t, w.Body.String())
			}

			if !tt.wantServiceCall {
				service.AssertNotCalled(t, "DeleteUser", mock.Anything, mock.Anything)
			}
		})
	}
}

func newDeleteTestRequest(t *testing.T, userID string) *http.Request {
	t.Helper()

	url, err := url.JoinPath("/users", userID)
	require.NoError(t, err)

	request := reqWithLogAndCtx(http.MethodDelete, url, nil)
	request.SetPathValue("id", userID)

	return request
}
