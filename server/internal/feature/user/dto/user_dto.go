package dto

import (
	"echo/internal/feature/user/validator"
	"time"

	"github.com/google/uuid"
	"github.com/invopop/validation"
)

type CreateUserRequest struct {
	Username string
	Email    string
}

func (r *CreateUserRequest) Validate() error {
	r.Username = validator.NormalizeUsername(r.Username)
	r.Email = validator.NormalizeEmail(r.Email)

	return validation.ValidateStruct(r,
		validation.Field(&r.Username, validator.UserUsernameRules...),
		validation.Field(&r.Email, validator.UserEmailRules...),
	)
}

type UpdateUserRequest struct {
	ID       uuid.UUID
	Username string
	Email    string
}

func (r *UpdateUserRequest) Validate() error {
	r.Username = validator.NormalizeUsername(r.Username)
	r.Email = validator.NormalizeEmail(r.Email)

	return validation.ValidateStruct(r,
		validation.Field(&r.ID, validator.UserIdRules...),
		validation.Field(&r.Username, validator.UserUsernameRules...),
		validation.Field(&r.Email, validator.UserEmailRules...),
	)
}

type UserResponse struct {
	ID        uuid.UUID
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
