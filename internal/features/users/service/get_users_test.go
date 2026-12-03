package users_service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_errors "github.com/Viperesss/todo-backend-app/internal/core/errors"
	core_mock_users "github.com/Viperesss/todo-backend-app/internal/core/mock/features/users"
	users_service "github.com/Viperesss/todo-backend-app/internal/features/users/service"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Ptr[T any](v T) *T {
	return &v
}

func TestGetUsers(t *testing.T) {
	ctx := context.Background()

	databaseErr := errors.New("DB return error")

	validUsers := []domain.User{
		{
			ID:       1,
			Version:  1,
			FullName: "Жмышенко Валерий Альбертович",
		},
		{
			ID:       2,
			Version:  3,
			FullName: "Марар Винрарович",
		},
	}

	type params struct {
		limit  *int
		offset *int
	}

	tests := []struct {
		name               string
		params             params
		reposUsers         []domain.User
		reposErr           error
		wantUsers          []domain.User
		wantErr            error
		wantRepositoryCall bool
	}{
		{
			name: "success with params",
			params: params{
				limit:  Ptr(1),
				offset: Ptr(1),
			},
			reposUsers:         validUsers,
			wantUsers:          validUsers,
			wantRepositoryCall: true,
		},
		{
			name: "limit < 0",
			params: params{
				limit: Ptr(-1),
			},
			wantErr:            core_errors.ErrInvalidArgument,
			wantRepositoryCall: false,
		},
		{
			name: "offset < 0",
			params: params{
				offset: Ptr(-1),
			},
			wantErr:            core_errors.ErrInvalidArgument,
			wantRepositoryCall: false,
		},
		{
			name:               "nil params",
			reposUsers:         validUsers,
			wantUsers:          validUsers,
			wantRepositoryCall: true,
		},
		{
			name: "zero params",
			params: params{
				limit:  Ptr(0),
				offset: Ptr(0),
			},
			reposUsers:         validUsers,
			wantUsers:          validUsers,
			wantRepositoryCall: true,
		},
		{
			name:               "repository error",
			reposErr:           databaseErr,
			wantErr:            databaseErr,
			wantRepositoryCall: true,
		},
		{
			name:               "repository return empty slice",
			reposUsers:         []domain.User{},
			wantUsers:          []domain.User{},
			wantRepositoryCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := core_mock_users.NewMockUsersRepository(t)
			service := users_service.NewService(repository)

			if tt.wantRepositoryCall {
				repository.
					EXPECT().
					GetUsers(ctx, tt.params.limit, tt.params.offset).
					Return(tt.reposUsers, tt.reposErr).
					Once()
			}

			users, err := service.GetUsers(ctx, tt.params.limit, tt.params.offset)

			if !tt.wantRepositoryCall {
				repository.AssertNotCalled(t, "GetUsers", mock.Anything, mock.Anything, mock.Anything)
			}

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.wantUsers, users)

		})
	}
}

// func (s *Service) GetUsers(ctx context.Context, limit, offset *int) ([]domain.User, error) {
// 	if limit != nil && *limit < 0 {
// 		return nil, fmt.Errorf("limit must be non-negatime: %w", core_errors.ErrInvalidArgument)
// 	}

// 	if offset != nil && *offset < 0 {
// 		return nil, fmt.Errorf("offset must be non-negatime: %w", core_errors.ErrInvalidArgument)
// 	}

// 	usersDomain, err := s.usersRepository.GetUsers(ctx, limit, offset)
// 	if err != nil {
// 		return nil, fmt.Errorf("get users: %w", err)
// 	}

// 	return usersDomain, nil
// }
