package users_transport_http_test

import (
	"encoding/json"
	"io"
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

func TestPatchUser(t *testing.T) {
	validServicePatchUser := domain.User{
		ID:          12,
		Version:     2,
		FullName:    "Жмышенко Валерий Альбертович",
		PhoneNumber: ptr("+12223334455"),
	}

	validPatchRespDTO := users_transport_http.PatchUserResponse{
		ID:          12,
		Version:     2,
		FullName:    "Жмышенко Валерий Альбертович",
		PhoneNumber: ptr("+12223334455"),
	}

	tests := []struct {
		name string

		userID string
		body   string

		expectedUserID    int
		expectedUserPatch domain.UserPatch

		serviceUser domain.User
		serviceErr  error

		wantStatusCode int
		wantResponse   users_transport_http.PatchUserResponse

		wantErrMessage  string
		wantServiceCall bool
	}{
		{
			name:           "GetIntPathValues error",
			userID:         invalidUserID,
			wantStatusCode: http.StatusBadRequest,
			wantErrMessage: "failed to get path value",
		},
		{
			name:           "DecodeAndValidateRequest error",
			userID:         validUserID,
			body:           `{"full_name":`,
			wantStatusCode: http.StatusBadRequest,
			wantErrMessage: "failed to decode and validate HTTP request",
		},
		{
			name:              "PatchUser service error",
			userID:            validUserID,
			body:              validBody,
			expectedUserID:    12,
			expectedUserPatch: validUserPatch,
			serviceErr:        serviceErr,
			wantStatusCode:    http.StatusInternalServerError,
			wantErrMessage:    "failed to patch user",
			wantServiceCall:   true,
		},
		{
			name:              "successful response",
			userID:            validUserID,
			body:              validBody,
			expectedUserID:    12,
			expectedUserPatch: validUserPatch,
			serviceUser:       validServicePatchUser,
			wantStatusCode:    http.StatusOK,
			wantResponse:      validPatchRespDTO,
			wantServiceCall:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newPatchUserTestRequest(tt.userID, strings.NewReader(tt.body))
			w := httptest.NewRecorder()

			service := users_transport_http_mock.NewMockUsersService(t)
			handler := users_transport_http.NewHandler(service)

			if tt.wantServiceCall {
				service.
					EXPECT().
					PatchUser(r.Context(), tt.expectedUserID, tt.expectedUserPatch).
					Return(tt.serviceUser, tt.serviceErr).
					Once()
			}

			handler.PatchUser(w, r)
			require.Equal(t, tt.wantStatusCode, w.Code)
			require.Equal(t, contentTypeJSON, w.Header().Get("Content-Type"))

			if tt.wantStatusCode == http.StatusOK {
				var got users_transport_http.PatchUserResponse

				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				require.Equal(t, tt.wantResponse, got)
			} else {
				var got map[string]string

				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				require.Equal(t, tt.wantErrMessage, got["message"])
				require.NotEmpty(t, got["error"])
			}

			if !tt.wantServiceCall {
				service.AssertNotCalled(t, "PatchUser", mock.Anything, mock.Anything, mock.Anything)
			}
		})
	}
}

func newPatchUserTestRequest(userID string, body io.Reader) *http.Request {
	request := reqWithLogAndCtx(http.MethodPatch, basePath, body)
	request.SetPathValue("id", userID)

	return request
}
