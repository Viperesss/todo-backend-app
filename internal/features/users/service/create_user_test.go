package users_service_test

import (
	"context"
	"testing"

	"github.com/Viperesss/todo-backend-app/internal/core/domain"
	core_mocks_users "github.com/Viperesss/todo-backend-app/internal/core/mocks/features/users"
	users_service "github.com/Viperesss/todo-backend-app/internal/features/users/service"
)

func TestCreateUser(t *testing.T) {
	type args struct {
		ctx  context.Context
		user domain.User
	}

	tests := []struct {
		name    string
		args    args
		want    domain.User
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				ctx: context.Background(),
				user: domain.User{
					ID:       1,
					Version:  1,
					FullName: "Марар",
				},
			},
			want: domain.User{
				ID:       1,
				Version:  1,
				FullName: "Марар",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := core_mocks_users.NewMockUsersRepository(t)

			repository.
				On("CreateUser", test.args.ctx, test.args.user).
				Return(test.want, nil)

			service := users_service.NewService(repository)

			got, err := service.CreateUser(test.args.ctx, test.args.user)
			if (err != nil) != test.wantErr {
				t.Errorf("CreateUser() error=`%v`, wantErr=`%v`", err, test.wantErr)
			}

			if got != test.want {
				t.Errorf("CreateUser() got = `%v`, want = `%v`", got, test.want)
			}
		})
	}
}

// func (s *Service) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
// 	if err := user.Validate(); err != nil {
// 		return domain.User{}, fmt.Errorf("validate user domain: %w", err)
// 	}

// 	user, err := s.usersRepository.CreateUser(ctx, user)
// 	if err != nil {
// 		return domain.User{}, fmt.Errorf("create user: %w", err)
// 	}

// 	return user, nil
// }

// 		{
// 			name: "succes",
// 			args: args{
// 				ctx:  context.TODO(),
// 				user: domain.NewUser(1, 1, "Жмышенко Валерий Альбертович", nil),
// 			},
// 			want: domain.NewUser(1, 1, "Жмышенко Валерий Альбертович", nil),
// 		},
// 		{
// 			name: "validation error",
// 			args: args{
// 				ctx:  context.TODO(),
// 				user: domain.NewUser(1, 1, "Да", nil),
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "repository error",
// 			args: args{
// 				ctx:  context.TODO(),
// 				user: domain.NewUser(1, 1, "Да", nil),
// 			},
// 			wantErr: true,
// 		},
