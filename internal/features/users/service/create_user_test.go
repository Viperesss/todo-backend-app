package users_service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	users_service "github.com/Viperesss/todo-backend-app/internal/features/users/service"
	core_mock_users "github.com/Viperesss/todo-backend-app/internal/features/users/service/mocks"
)

func TestCreateUser(t *testing.T) {
	ctx := context.Background()

	validUser := domain.NewUser(
		1,
		1,
		"Жмышенко Валерий Альбертович",
		nil,
	)

	invalidUser := domain.User{}

	createdUser := domain.NewUser(
		10,
		1,
		"Жмышенко Валерий Альбертович",
		nil,
	)

	repositoryErr := errors.New("database connection failed")

	tests := []struct {
		name           string
		user           domain.User
		repositoryUser domain.User
		repositoryErr  error
		wantUser       domain.User
		wantErr        bool
		wantRepoCall   bool
	}{
		{
			name:           "success",
			user:           validUser,
			repositoryUser: createdUser,
			wantUser:       createdUser,
			wantRepoCall:   true,
		},
		{
			name:    "validation error",
			user:    invalidUser,
			wantErr: true,
		},
		{
			name:          "repository error",
			user:          validUser,
			repositoryErr: repositoryErr,
			wantErr:       true,
			wantRepoCall:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := core_mock_users.NewMockUsersRepository(t)

			if tt.wantRepoCall {
				repository.EXPECT().
					CreateUser(ctx, tt.user).
					Return(tt.repositoryUser, tt.repositoryErr).
					Once()
			}

			service := users_service.NewService(repository)

			got, err := service.CreateUser(ctx, tt.user)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantUser, got)

			if tt.repositoryErr != nil {
				assert.ErrorIs(t, err, tt.repositoryErr)
			}

			if !tt.wantRepoCall {
				repository.AssertNotCalled(
					t,
					"CreateUser",
					ctx,
					tt.user,
				)
			}
		})
	}
}
