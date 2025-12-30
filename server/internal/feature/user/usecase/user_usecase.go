package usecase

import (
	"context"
	"echo/internal/core/logger"
	"echo/internal/feature/user/domain"
	"echo/internal/feature/user/dto"
	"echo/internal/feature/user/repository"

	"github.com/google/uuid"
)

type UserUseCase struct {
	userRepo repository.UserRepository
	logger   logger.AppLogger
}

func NewUserUseCase(userRepo repository.UserRepository, logger logger.AppLogger) *UserUseCase {
	return &UserUseCase{
		userRepo: userRepo,
		logger:   logger,
	}
}

func (uc *UserUseCase) CreateUserUseCase(ctx context.Context, user *dto.CreateUserRequest) (*dto.UserResponse, error) {
	uc.logger.Info("Validating CreateUserRequest")
	if err := user.Validate(); err != nil {
		uc.logger.Error("Invalid CreateUserRequest", err)
		return nil, err
	}

	uc.logger.Info("Creating A New User")
	userEntity, err := domain.NewUser(user.Username, user.Email)
	if err != nil {
		uc.logger.Error("Error Creating User Entity", err)
		return nil, err
	}

	existsUsername, existsEmail, err := uc.userRepo.ExistsByUsernameOrEmail(ctx, userEntity.Username, userEntity.Email)
	if err != nil {
		uc.logger.Error("Error Checking User Existence", err)
		return nil, err
	}

	if existsUsername {
		uc.logger.Warn("Username Already Exists")
		return nil, domain.ErrUsernameAlreadyExists
	}

	if existsEmail {
		uc.logger.Warn("Email Already Exists")
		return nil, domain.ErrEmailAlreadyExists
	}

	uc.logger.Info("Creating New User Into The Repository")
	createdUser, err := uc.userRepo.CreateUser(ctx, userEntity)
	if err != nil {
		uc.logger.Error("Error Creating User In Repository", err)
		return nil, err
	}

	uc.logger.Info("User Created Successfully")
	return uc.toUserResponse(createdUser), nil
}

func (uc *UserUseCase) GetUserByIdUseCase(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	uc.logger.Info("Fetching User By Id: " + id.String())
	userEntity, err := uc.userRepo.GetUserById(ctx, id)
	if err != nil {
		uc.logger.Error("Error Fetching User", err)
		return nil, err
	}

	uc.logger.Info("User Fetched Successfully")
	return uc.toUserResponse(userEntity), nil
}

func (uc *UserUseCase) UpdateUserUseCase(ctx context.Context, user *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	uc.logger.Info("Validating CreateUserRequest")
	if err := user.Validate(); err != nil {
		uc.logger.Error("Invalid CreateUserRequest", err)
		return nil, err
	}

	uc.logger.Info("Fetching User By Id: " + user.ID.String())
	userEntity, err := uc.userRepo.GetUserById(ctx, user.ID)
	if err != nil {
		uc.logger.Error("Error Fetching User", err)
		return nil, err
	}

	if user.Username == userEntity.Username && user.Email == userEntity.Email {
		uc.logger.Info("No Changes Detected In User Details")
		return uc.toUserResponse(userEntity), nil
	}

	uc.logger.Info("Updating User Details")
	params := &domain.UserDomainUpdateParams{
		Username: user.Username,
		Email:    user.Email,
	}
	if err := userEntity.Update(params); err != nil {
		uc.logger.Error("Error Updating User Entity", err)
		return nil, err
	}

	existsUsername, existsEmail, err := uc.userRepo.ExistsByUsernameOrEmailExcludeSelf(ctx, userEntity.ID, userEntity.Username, userEntity.Email)
	if err != nil {
		uc.logger.Error("Error Checking User Existence", err)
		return nil, err
	}

	if existsUsername {
		uc.logger.Warn("Username Already Exists")
		return nil, domain.ErrUsernameAlreadyExists
	}

	if existsEmail {
		uc.logger.Warn("Email Already Exists")
		return nil, domain.ErrEmailAlreadyExists
	}

	uc.logger.Info("Updating User In The Repository")
	updatedUser, err := uc.userRepo.UpdateUser(ctx, userEntity)
	if err != nil {
		uc.logger.Error("Error Updating User In Repository", err)
		return nil, err
	}

	uc.logger.Info("User Updated Successfully")
	return uc.toUserResponse(updatedUser), nil
}

func (uc *UserUseCase) DeleteUserUseCase(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	uc.logger.Info("Deleting User")
	userEntity, err := uc.userRepo.DeleteUser(ctx, id)
	if err != nil {
		uc.logger.Error("Error Deleting User", err)
		return nil, err
	}

	uc.logger.Info("User Deleted Successfully")
	return uc.toUserResponse(userEntity), nil
}

func (uc *UserUseCase) GetUsersUseCase(ctx context.Context) ([]*dto.UserResponse, error) {
	uc.logger.Info("Fetching All Users")
	users, err := uc.userRepo.GetAllUsers(ctx)
	if err != nil {
		uc.logger.Error("Error Fetching Users", err)
		return nil, err
	}

	uc.logger.Info("Users Fetched Successfully")

	usersResponse := make([]*dto.UserResponse, 0, len(users))
	for _, user := range users {
		usersResponse = append(usersResponse, uc.toUserResponse(user))
	}

	return usersResponse, nil
}

func (uc *UserUseCase) toUserResponse(u *domain.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
