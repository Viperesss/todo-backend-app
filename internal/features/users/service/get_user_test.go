package users_service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_errors "github.com/Viperesss/todo-backend-app/internal/core/errors"
	users_service "github.com/Viperesss/todo-backend-app/internal/features/users/service"
	core_mock_users "github.com/Viperesss/todo-backend-app/internal/features/users/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	ctx := context.Background()

	databaseErr := errors.New("DB return error")

	validUser := domain.User{
		ID:       12,
		Version:  1,
		FullName: "Жмышенко Валерий Альбертович",
	}
	wantUser := validUser

	tests := []struct {
		name      string
		userID    int
		reposUser domain.User
		reposErr  error
		wantUser  domain.User
		wantErr   error
	}{
		{
			name:      "success",
			userID:    validUser.ID,
			reposUser: validUser,
			wantUser:  wantUser,
		},
		{
			name:     "user not found",
			userID:   6,
			reposErr: core_errors.ErrNotFound,
			wantErr:  core_errors.ErrNotFound,
		},
		{
			name:     "repository error",
			userID:   validUser.ID,
			reposErr: databaseErr,
			wantErr:  databaseErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := core_mock_users.NewMockUsersRepository(t)
			service := users_service.NewService(repository)

			repository.
				EXPECT().
				GetUser(ctx, tt.userID).
				Return(tt.reposUser, tt.reposErr).
				Once()

			user, err := service.GetUser(ctx, tt.userID)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantUser, user)
		})
	}
}
