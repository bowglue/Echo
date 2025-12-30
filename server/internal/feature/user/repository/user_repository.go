package repository

import (
	"context"

	"echo/internal/feature/user/domain"
	"echo/internal/shared/helpers"
	"echo/internal/sql/store"

	"github.com/google/uuid"
)

type UserRepository struct {
	query *store.Queries
}

func NewUserRepository(query *store.Queries) *UserRepository {
	return &UserRepository{
		query: query,
	}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	params := store.CreateUserParams{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
	createdUser, err := r.query.CreateUser(ctx, params)

	if err != nil {
		return nil, err
	}

	return r.toDomain(createdUser), nil
}

func (r *UserRepository) ExistsByUsernameOrEmail(ctx context.Context, username string, email string) (bool, bool, error) {
	params := store.ExistsByUsernameOrEmailParams{
		Username: username,
		Email:    email,
	}

	row, err := r.query.ExistsByUsernameOrEmail(ctx, params)
	if err != nil {
		return false, false, err
	}
	return row.UsernameExists == 1, row.EmailExists == 1, nil
}

func (r *UserRepository) ExistsByUsernameOrEmailExcludeSelf(ctx context.Context, id uuid.UUID, username string, email string) (bool, bool, error) {
	params := store.ExistsByUsernameOrEmailExcludeSelfParams{
		ID:       id,
		Username: username,
		Email:    email,
	}

	row, err := r.query.ExistsByUsernameOrEmailExcludeSelf(ctx, params)
	if err != nil {
		return false, false, err
	}

	return row.UsernameExists == 1, row.EmailExists == 1, nil
}

func (r *UserRepository) GetUserById(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := r.query.GetUserById(ctx, id)
	if err := helpers.ValidateRecordFound(err, domain.ErrUserNotFound); err != nil {
		return nil, err
	}

	return r.toDomain(user), nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	updatedUser, err := r.query.UpdateUser(ctx, store.UpdateUserParams{
		Username:  user.Username,
		Email:     user.Email,
		UpdatedAt: user.UpdatedAt,
		ID:        user.ID,
	})
	if err != nil {
		return nil, err
	}
	return r.toDomain(updatedUser), nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := r.query.DeleteUser(ctx, id)
	if err := helpers.ValidateRecordFound(err, domain.ErrUserNotFound); err != nil {
		return nil, err
	}
	return r.toDomain(user), nil
}

func (r *UserRepository) GetAllUsers(ctx context.Context) ([]*domain.User, error) {
	users, err := r.query.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}

	domainUsers := make([]*domain.User, 0, len(users))
	for _, u := range users {
		domainUsers = append(domainUsers, r.toDomain(u))
	}
	return domainUsers, nil
}

func (r *UserRepository) toDomain(storageUser store.User) *domain.User {
	return &domain.User{
		ID:        storageUser.ID,
		Username:  storageUser.Username,
		Email:     storageUser.Email,
		CreatedAt: storageUser.CreatedAt,
		UpdatedAt: storageUser.UpdatedAt,
	}
}
