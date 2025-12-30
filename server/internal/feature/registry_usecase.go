package feature

import (
	"echo/internal/core/logger"
	"echo/internal/feature/user/usecase"
)

type RegistryUseCase struct {
	UserUseCase usecase.UserUseCase
}

func NewRegistryUseCase(reg *RegistryRepository, logger *logger.AppLogger) *RegistryUseCase {
	return &RegistryUseCase{
		UserUseCase: *usecase.NewUserUseCase(*reg.UserRepo, *logger),
	}
}
