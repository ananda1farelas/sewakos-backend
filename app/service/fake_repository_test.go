package service

import (
	"context"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
)

type fakeUserRepository struct {
	users  map[string]*model.User
	nextID int
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{users: make(map[string]*model.User), nextID: 1}
}

func (f *fakeUserRepository) Create(ctx context.Context, u *model.User) (*model.User, error) {
	if _, exists := f.users[u.Email]; exists {
		return nil, repository.ErrDuplicate
	}
	u.ID = f.nextID
	f.nextID++
	f.users[u.Email] = u
	return u, nil
}

func (f *fakeUserRepository) FindByID(ctx context.Context, id int) (*model.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	u, ok := f.users[email]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func (f *fakeUserRepository) FindAll(ctx context.Context, q model.ListQuery) ([]model.User, int, error) {
	var result []model.User
	for _, u := range f.users {
		result = append(result, *u)
	}
	return result, len(result), nil
}

func (f *fakeUserRepository) UpdateStatus(ctx context.Context, id int, isActive bool) error {
	for _, u := range f.users {
		if u.ID == id {
			u.IsActive = isActive
			return nil
		}
	}
	return repository.ErrNotFound
}

func (f *fakeUserRepository) UpdateRole(ctx context.Context, id int, role string) error {
	for _, u := range f.users {
		if u.ID == id {
			u.Role = role
			return nil
		}
	}
	return repository.ErrNotFound
}

type fakeTokenRepository struct {
	tokens map[string]*repository.RefreshToken
}

func newFakeTokenRepository() *fakeTokenRepository {
	return &fakeTokenRepository{tokens: make(map[string]*repository.RefreshToken)}
}

func (f *fakeTokenRepository) Store(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {
	f.tokens[tokenHash] = &repository.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (f *fakeTokenRepository) FindActive(ctx context.Context, tokenHash string) (*repository.RefreshToken, error) {
	t, ok := f.tokens[tokenHash]
	if !ok || t.RevokedAt != nil {
		return nil, repository.ErrNotFound
	}
	return t, nil
}

func (f *fakeTokenRepository) Revoke(ctx context.Context, tokenHash string) error {
	if t, ok := f.tokens[tokenHash]; ok {
		now := time.Now()
		t.RevokedAt = &now
	}
	return nil
}

func (f *fakeTokenRepository) RevokeAllByUser(ctx context.Context, userID int) error {
	for _, t := range f.tokens {
		if t.UserID == userID {
			now := time.Now()
			t.RevokedAt = &now
		}
	}
	return nil
}
