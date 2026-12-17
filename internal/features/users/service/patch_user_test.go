package users_service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	users_service "github.com/Viperesss/todo-backend-app/internal/features/users/service"
	core_mock_users "github.com/Viperesss/todo-backend-app/internal/features/users/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPatchUser(t *testing.T) {
	ctx := context.Background()

	databaseErr := errors.New("DB return error")
	patchUserErr := errors.New("ApplyPatch return error")

	invalidPatch := domain.UserPatch{
		FullName: domain.Nullable[string]{
			Value: Ptr(""),
			Set:   true,
		},
	}

	validPatch := domain.UserPatch{
		FullName: domain.Nullable[string]{
			Value: Ptr("Новое имя"),
			Set:   true,
		},
	}

	validUser := domain.User{
		ID:       12,
		Version:  1,
		FullName: "Жмышенко Валерий Альбертович",
	}

	wantUser := domain.User{
		ID:       12,
		Version:  1,
		FullName: "Новое имя",
	}

	tests := []struct {
		name          string
		id            int
		patch         domain.UserPatch
		reposUser     domain.User
		reposErr      error
		patchedUser   domain.User
		patchedErr    error
		wantPatchUser domain.User
		wantUser      domain.User
		wantErr       bool
		wantPatchCall bool
	}{
		{
			name:          "success",
			id:            12,
			patch:         validPatch,
			reposUser:     validUser,
			patchedUser:   wantUser,
			wantPatchUser: wantUser,
			wantUser:      wantUser,
			wantPatchCall: true,
		},
		{
			name:     "getUser error",
			id:       12,
			patch:    validPatch,
			reposErr: databaseErr,
			wantErr:  true,
		},
		{
			name:      "ApplyPatch error",
			id:        12,
			patch:     invalidPatch,
			reposUser: validUser,
			wantErr:   true,
		},
		{
			name:          "patchUser error",
			id:            12,
			patch:         validPatch,
			reposUser:     validUser,
			patchedErr:    patchUserErr,
			wantPatchUser: wantUser,
			wantPatchCall: true,
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := core_mock_users.NewMockUsersRepository(t)
			service := users_service.NewService(repository)

			repository.
				EXPECT().
				GetUser(ctx, tt.id).
				Return(tt.reposUser, tt.reposErr).
				Once()

			if tt.wantPatchCall {
				repository.
					EXPECT().
					PatchUser(ctx, tt.id, tt.wantPatchUser).
					Return(tt.patchedUser, tt.patchedErr).
					Once()
			}

			user, err := service.PatchUser(ctx, tt.id, tt.patch)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantUser, user)

		})
	}
}
