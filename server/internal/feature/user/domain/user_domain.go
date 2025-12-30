package domain

import (
	"echo/internal/feature/user/validator"
	"time"

	"github.com/google/uuid"
	"github.com/invopop/validation"
)

type User struct {
	ID        uuid.UUID
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserDomainUpdateParams struct {
	Username string
	Email    string
}

func NewUser(username, email string) (*User, error) {
	now := time.Now()
	normalizedUsername := validator.NormalizeUsername(username)
	normalizedEmail := validator.NormalizeEmail(email)

	user := &User{
		ID:        uuid.New(),
		Username:  normalizedUsername,
		Email:     normalizedEmail,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := validation.ValidateStruct(user,
		validation.Field(&user.ID, validator.UserIdRules...),
		validation.Field(&user.Username, validator.UserUsernameRules...),
		validation.Field(&user.Email, validator.UserEmailRules...),
	)

	if err != nil {
		return nil, err
	}

	return user, nil

}

func (u *User) Update(params *UserDomainUpdateParams) error {
	now := time.Now()
	params.Username = validator.NormalizeUsername(params.Username)
	params.Email = validator.NormalizeEmail(params.Email)

	if err := validation.ValidateStruct(params,
		validation.Field(&params.Username, validator.UserUsernameRules...),
		validation.Field(&params.Email, validator.UserEmailRules...),
	); err != nil {
		return err
	}

	u.Username = params.Username
	u.Email = params.Email
	u.UpdatedAt = now

	return nil
}
