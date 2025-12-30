package feature

import (
	"echo/internal/feature/user/repository"
	"echo/internal/sql/store"
)

type RegistryRepository struct {
	UserRepo *repository.UserRepository
}

func NewRegistryRepository(query *store.Queries) *RegistryRepository {
	return &RegistryRepository{
		UserRepo: repository.NewUserRepository(query),
	}
}
