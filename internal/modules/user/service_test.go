package user

import (
	"context"
	"errors"
	"testing"

	"github.com/rafialfauzan/layrd/pkg/database"
	"github.com/rafialfauzan/layrd/pkg/utils"
	"gorm.io/gorm"
)

type testUserRepository struct {
	findByEmailUser    *User
	findByEmailErr     error
	findByUsernameUser *User
	findByUsernameErr  error
	createdUser        *User
}

func (r *testUserRepository) FindByID(context.Context, any) (*User, error) {
	return nil, database.ErrRecordNotFound
}

func (r *testUserRepository) FindAll(context.Context, int, int, map[string]any, string) ([]User, int64, error) {
	return nil, 0, nil
}

func (r *testUserRepository) Create(_ context.Context, user *User) error {
	r.createdUser = user
	return nil
}

func (r *testUserRepository) Update(context.Context, *User) error { return nil }
func (r *testUserRepository) Delete(context.Context, any) error   { return nil }
func (r *testUserRepository) WithTx(*gorm.DB) database.BaseRepository[User] {
	return nil
}
func (r *testUserRepository) DB() *gorm.DB { return nil }
func (r *testUserRepository) FindByEmail(context.Context, string) (*User, error) {
	return r.findByEmailUser, r.findByEmailErr
}
func (r *testUserRepository) FindByUsername(context.Context, string) (*User, error) {
	if r.findByUsernameErr != nil {
		return r.findByUsernameUser, r.findByUsernameErr
	}
	if r.findByUsernameUser == nil {
		return nil, database.ErrRecordNotFound
	}
	return r.findByUsernameUser, nil
}

func TestCreateUserDoesNotIgnoreEmailLookupErrors(t *testing.T) {
	lookupErr := errors.New("database unavailable")
	repo := &testUserRepository{findByEmailErr: lookupErr}

	_, err := NewService(repo).CreateUser(context.Background(), &CreateUserRequest{
		Username: "tester",
		Email:    "tester@example.com",
		Password: "long-password",
	})
	if !errors.Is(err, lookupErr) {
		t.Fatalf("CreateUser() error = %v, want %v", err, lookupErr)
	}
	if repo.createdUser != nil {
		t.Fatal("CreateUser() persisted a user after an email lookup failure")
	}
}

func TestCreateUserAssignsUnprivilegedRole(t *testing.T) {
	repo := &testUserRepository{findByEmailErr: database.ErrRecordNotFound}

	if _, err := NewService(repo).CreateUser(context.Background(), &CreateUserRequest{
		Username: "tester",
		Email:    "tester@example.com",
		Password: "long-password",
	}); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if repo.createdUser == nil || repo.createdUser.Role != "user" {
		t.Fatalf("created role = %v, want user", repo.createdUser)
	}
	if repo.createdUser.Password == "long-password" {
		t.Fatal("CreateUser() stored the plaintext password")
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	repo := &testUserRepository{findByEmailUser: &User{Email: "tester@example.com"}}

	_, err := NewService(repo).CreateUser(context.Background(), &CreateUserRequest{
		Username: "tester",
		Email:    "tester@example.com",
		Password: "long-password",
	})
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("CreateUser() error = %v, want %v", err, ErrUserAlreadyExists)
	}
}

func TestAuthenticateAcceptsEmailOrUsernameAndRejectsInvalidCredentials(t *testing.T) {
	passwordHash, err := utils.HashPassword("long-password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	activeUser := &User{
		ID:       1,
		Username: "tester",
		Email:    "tester@example.com",
		Password: passwordHash,
		Role:     "user",
		IsActive: true,
	}

	tests := []struct {
		name        string
		identifier  string
		password    string
		emailUser   *User
		emailErr    error
		username    *User
		usernameErr error
		wantErr     error
	}{
		{
			name:       "email",
			identifier: "tester@example.com",
			password:   "long-password",
			emailUser:  activeUser,
		},
		{
			name:       "username",
			identifier: "tester",
			password:   "long-password",
			emailErr:   database.ErrRecordNotFound,
			username:   activeUser,
		},
		{
			name:       "wrong password",
			identifier: "tester@example.com",
			password:   "wrong-password",
			emailUser:  activeUser,
			wantErr:    ErrInvalidCredentials,
		},
		{
			name:       "inactive user",
			identifier: "tester@example.com",
			password:   "long-password",
			emailUser:  &User{ID: 1, Password: passwordHash, IsActive: false},
			wantErr:    ErrInvalidCredentials,
		},
		{
			name:        "unknown user",
			identifier:  "missing",
			password:    "long-password",
			emailErr:    database.ErrRecordNotFound,
			usernameErr: database.ErrRecordNotFound,
			wantErr:     ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &testUserRepository{
				findByEmailUser:    tt.emailUser,
				findByEmailErr:     tt.emailErr,
				findByUsernameUser: tt.username,
				findByUsernameErr:  tt.usernameErr,
			}
			user, err := NewService(repo).Authenticate(context.Background(), tt.identifier, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Authenticate() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && user != activeUser {
				t.Fatalf("Authenticate() user = %#v, want %#v", user, activeUser)
			}
		})
	}
}
