// File: internal/domain/users/service_test.go

package users

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRepo implements a simple in-memory user repository for testing.
type mockRepo struct {
	users map[string]*User
}

func newMockRepo() *mockRepo {
	return &mockRepo{users: make(map[string]*User)}
}

func (m *mockRepo) Create(ctx context.Context, user *User) error {
	user.ID = uuid.New()
	user.IsActive = true
	user.Roles = []Role{RoleUser}
	m.users[user.ID.String()] = user
	return nil
}

func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	user, ok := m.users[id.String()]
	if !ok {
		return nil, &UserNotFoundError{ID: id.String()}
	}
	return user, nil
}

func (m *mockRepo) GetByEmail(ctx context.Context, email string) (*User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, &UserNotFoundError{ID: email}
}

func (m *mockRepo) List(ctx context.Context, cursor string, limit int, email string, isActive *bool) ([]*User, int, string, error) {
	var result []*User
	for _, u := range m.users {
		if email == "" || u.Email == email {
			result = append(result, u)
		}
	}
	return result, len(result), "", nil
}

func (m *mockRepo) Update(ctx context.Context, user *User) error {
	m.users[user.ID.String()] = user
	return nil
}

func (m *mockRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if _, ok := m.users[id.String()]; !ok {
		return &UserNotFoundError{ID: id.String()}
	}
	delete(m.users, id.String())
	return nil
}

func (m *mockRepo) EmailExists(ctx context.Context, email string, excludeID *uuid.UUID) (bool, error) {
	for _, u := range m.users {
		if u.Email == email {
			if excludeID != nil && u.ID == *excludeID {
				continue
			}
			return true, nil
		}
	}
	return false, nil
}

func (m *mockRepo) GetRoles(ctx context.Context, userID uuid.UUID) ([]Role, error) {
	user, ok := m.users[userID.String()]
	if !ok {
		return nil, &UserNotFoundError{ID: userID.String()}
	}
	return user.Roles, nil
}

func (m *mockRepo) SetRoles(ctx context.Context, userID uuid.UUID, roles []Role) error {
	user, ok := m.users[userID.String()]
	if !ok {
		return &UserNotFoundError{ID: userID.String()}
	}
	user.Roles = roles
	return nil
}

// mockCache implements a no-op cache for testing.
type mockCache struct{}

func (m *mockCache) Get(ctx context.Context, key string, dest interface{}) (bool, error) {
	return false, nil
}

func (m *mockCache) Set(ctx context.Context, key string, value interface{}, ttl int) error {
	return nil
}

func (m *mockCache) Delete(ctx context.Context, keys ...string) error {
	return nil
}

func TestCreateUser(t *testing.T) {
	t.Parallel()

	repo := newMockRepo()
	cache := &mockCache{}
	logger := zerolog.Nop()
	svc := NewService(repo, cache, &logger)

	t.Run("successful creation", func(t *testing.T) {
		req := &CreateUserRequest{
			Email:     "test@example.com",
			Password:  "ValidPass123!@#",
			FirstName: "John",
			LastName:  "Doe",
		}

		resp, err := svc.Create(context.Background(), req)
		require.NoError(t, err)
		assert.NotEmpty(t, resp.ID)
		assert.Equal(t, "test@example.com", resp.Email)
		assert.True(t, resp.IsActive)
		assert.Contains(t, resp.Roles, RoleUser)
	})

	t.Run("duplicate email", func(t *testing.T) {
		req := &CreateUserRequest{
			Email:     "test@example.com",
			Password:  "ValidPass123!@#",
			FirstName: "Jane",
			LastName:  "Doe",
		}

		_, err := svc.Create(context.Background(), req)
		require.Error(t, err)
		assert.IsType(t, &EmailExistsError{}, err)
	})
}

func TestGetUser(t *testing.T) {
	t.Parallel()

	repo := newMockRepo()
	cache := &mockCache{}
	logger := zerolog.Nop()
	svc := NewService(repo, cache, &logger)

	// Create a user first
	created, err := svc.Create(context.Background(), &CreateUserRequest{
		Email:     "getuser@example.com",
		Password:  "ValidPass123!@#",
		FirstName: "Test",
		LastName:  "User",
	})
	require.NoError(t, err)

	t.Run("get by existing ID", func(t *testing.T) {
		resp, err := svc.GetByID(context.Background(), created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, resp.ID)
		assert.Equal(t, "getuser@example.com", resp.Email)
	})

	t.Run("get by non-existent ID", func(t *testing.T) {
		_, err := svc.GetByID(context.Background(), uuid.New())
		require.Error(t, err)
	})

	t.Run("get by email", func(t *testing.T) {
		user, err := svc.GetByEmail(context.Background(), "getuser@example.com")
		require.NoError(t, err)
		assert.Equal(t, created.ID, user.ID)
	})
}

func TestUpdateUser(t *testing.T) {
	t.Parallel()

	repo := newMockRepo()
	cache := &mockCache{}
	logger := zerolog.Nop()
	svc := NewService(repo, cache, &logger)

	created, err := svc.Create(context.Background(), &CreateUserRequest{
		Email:     "update@example.com",
		Password:  "ValidPass123!@#",
		FirstName: "Original",
		LastName:  "Name",
	})
	require.NoError(t, err)

	t.Run("update first name", func(t *testing.T) {
		resp, err := svc.Update(context.Background(), created.ID, &UpdateUserRequest{
			FirstName: "Updated",
		})
		require.NoError(t, err)
		assert.Equal(t, "Updated", resp.FirstName)
		assert.Equal(t, "Name", resp.LastName)
	})

	t.Run("update email to existing", func(t *testing.T) {
		// Create another user
		_, err := svc.Create(context.Background(), &CreateUserRequest{
			Email:     "other@example.com",
			Password:  "ValidPass123!@#",
			FirstName: "Other",
			LastName:  "User",
		})
		require.NoError(t, err)

		_, err = svc.Update(context.Background(), created.ID, &UpdateUserRequest{
			Email: "other@example.com",
		})
		require.Error(t, err)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()

	repo := newMockRepo()
	cache := &mockCache{}
	logger := zerolog.Nop()
	svc := NewService(repo, cache, &logger)

	created, err := svc.Create(context.Background(), &CreateUserRequest{
		Email:     "delete@example.com",
		Password:  "ValidPass123!@#",
		FirstName: "Delete",
		LastName:  "Me",
	})
	require.NoError(t, err)

	t.Run("delete existing user", func(t *testing.T) {
		err := svc.Delete(context.Background(), created.ID)
		require.NoError(t, err)

		_, err = svc.GetByID(context.Background(), created.ID)
		require.Error(t, err)
	})

	t.Run("delete non-existent user", func(t *testing.T) {
		err := svc.Delete(context.Background(), uuid.New())
		require.Error(t, err)
	})
}

func TestPasswordHashing(t *testing.T) {
	t.Parallel()

	t.Run("hash and verify", func(t *testing.T) {
		password := "MySecurePass123!@#"
		hash, err := hashPassword(password)
		require.NoError(t, err)
		assert.NotEmpty(t, hash)

		valid, err := VerifyPassword(password, hash)
		require.NoError(t, err)
		assert.True(t, valid)
	})

	t.Run("wrong password fails", func(t *testing.T) {
		password := "MySecurePass123!@#"
		hash, err := hashPassword(password)
		require.NoError(t, err)

		valid, err := VerifyPassword("WrongPassword123!@#", hash)
		require.NoError(t, err)
		assert.False(t, valid)
	})

	t.Run("invalid hash format", func(t *testing.T) {
		_, err := VerifyPassword("password", "invalid-hash-format")
		require.Error(t, err)
	})
}
