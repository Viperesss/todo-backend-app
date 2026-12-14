package users_service_test

import (
	"context"
	"errors"
	"testing"

	users_service "github.com/Viperesss/todo-backend-app/internal/features/users/service"
	core_mock_users "github.com/Viperesss/todo-backend-app/internal/features/users/service/mocks"
	"github.com/stretchr/testify/require"
)

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()

	databaseErr := errors.New("DB return error")

	tests := []struct {
		name          string
		id            int
		repositoryErr error
		wantErr       error
	}{
		{
			name: "success",
			id:   1,
		},
		{
			name:          "repository error",
			id:            1,
			repositoryErr: databaseErr,
			wantErr:       databaseErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := core_mock_users.NewMockUsersRepository(t)
			service := users_service.NewService(repository)

			repository.
				EXPECT().
				DeleteUser(ctx, tt.id).
				Return(tt.repositoryErr).
				Once()

			err := service.DeleteUser(ctx, tt.id)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
