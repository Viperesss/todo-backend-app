package users_transport_http_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_errors "github.com/Viperesss/todo-backend-app/internal/core/errors"
	users_transport_http "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http"
	users_transport_http_mock "github.com/Viperesss/todo-backend-app/internal/features/users/transport/http/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetUsers(t *testing.T) {
	users := []domain.User{
		{ID: 1, Version: 1, FullName: "Петя Бухгалтер"},
		{ID: 2, Version: 3, FullName: "Джонни Сильверхенд"},
		{ID: 3, Version: 1, FullName: "Василий Пупкин"},
		{ID: 4, Version: 7, FullName: "Людвиг Ван Безработный"},
		{ID: 5, Version: 2, FullName: "Аркадий Неплатёжеспособный"},
	}

	limit1 := 1
	offset1 := 1
	limit5 := 5
	negative := -1

	tests := []struct {
		name string

		limit  string
		offset string

		expectedLimit  *int
		expectedOffset *int

		ServiceUsers []domain.User
		ServiceErr   error

		wantStatusCode   int
		wantResponse     users_transport_http.GetUsersResponse
		wantErrorMessage string

		wantServiceCall bool
	}{
		{
			name: "without params",

			ServiceUsers:    users,
			wantStatusCode:  http.StatusOK,
			wantResponse:    usersDTOFromDomainsForTest(users),
			wantServiceCall: true,
		},
		{
			name: "only limit",

			limit: "1",

			expectedLimit: &limit1,

			ServiceUsers:    users[:1],
			wantStatusCode:  http.StatusOK,
			wantResponse:    usersDTOFromDomainsForTest(users[:1]),
			wantServiceCall: true,
		},
		{
			name: "only offset",

			offset: "1",

			expectedOffset: &offset1,

			ServiceUsers:    users[1:],
			wantStatusCode:  http.StatusOK,
			wantResponse:    usersDTOFromDomainsForTest(users[1:]),
			wantServiceCall: true,
		},
		{
			name: "limit and offset",

			limit:  "1",
			offset: "1",

			expectedLimit:  &limit1,
			expectedOffset: &offset1,

			ServiceUsers:    users[1:2],
			wantStatusCode:  http.StatusOK,
			wantResponse:    usersDTOFromDomainsForTest(users[1:2]),
			wantServiceCall: true,
		},
		{
			name: "invalid limit",

			limit: "abc",

			wantStatusCode:   http.StatusBadRequest,
			wantErrorMessage: "couldn't get limit or offset from query parameters",
		},
		{
			name: "invalid offset",

			offset: "abc",

			wantStatusCode:   http.StatusBadRequest,
			wantErrorMessage: "couldn't get limit or offset from query parameters",
		},
		{
			name: "negative limit",

			limit: "-1",

			expectedLimit: &negative,

			ServiceErr:       fmt.Errorf("limit must be non-negative: %w", core_errors.ErrInvalidArgument),
			wantStatusCode:   http.StatusBadRequest,
			wantErrorMessage: "failed to get users",
			wantServiceCall:  true,
		},
		{
			name: "negative offset",

			offset: "-1",

			expectedOffset: &negative,

			ServiceErr:       fmt.Errorf("offset must be non-negative: %w", core_errors.ErrInvalidArgument),
			wantStatusCode:   http.StatusBadRequest,
			wantErrorMessage: "failed to get users",
			wantServiceCall:  true,
		},
		{
			name: "service error",

			limit: "5",

			expectedLimit: &limit5,

			ServiceErr:       errors.New("database connection lost"),
			wantStatusCode:   http.StatusInternalServerError,
			wantErrorMessage: "failed to get users",
			wantServiceCall:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newGetUsersTestRequest(tt.limit, tt.offset)
			w := httptest.NewRecorder()

			service := users_transport_http_mock.NewMockUsersService(t)
			handler := users_transport_http.NewHandler(service)

			if tt.wantServiceCall {
				service.
					EXPECT().
					GetUsers(r.Context(), tt.expectedLimit, tt.expectedOffset).
					Return(tt.ServiceUsers, tt.ServiceErr).
					Once()
			}

			handler.GetUsers(w, r)
			require.Equal(t, tt.wantStatusCode, w.Code)
			require.Equal(t, contentTypeJSON, w.Header().Get("Content-Type"))

			if tt.wantStatusCode == http.StatusOK {
				var got users_transport_http.GetUsersResponse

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
				service.AssertNotCalled(t, "GetUsers", mock.Anything, mock.Anything, mock.Anything)
			}
		})
	}
}

func newGetUsersTestRequest(limit, offset string) *http.Request {
	r := reqWithLogAndCtx(http.MethodGet, basePath, nil)

	query := r.URL.Query()
	if limit != "" {
		query.Set("limit", limit)
	}

	if offset != "" {
		query.Set("offset", offset)
	}

	r.URL.RawQuery = query.Encode()

	return r
}

func usersDTOFromDomainsForTest(users []domain.User) users_transport_http.GetUsersResponse {
	response := make(users_transport_http.GetUsersResponse, len(users))

	for i, user := range users {
		response[i] = users_transport_http.UserDTOResponse{
			ID:          user.ID,
			Version:     user.Version,
			FullName:    user.FullName,
			PhoneNumber: user.PhoneNumber,
		}
	}

	return response
}
