package validator

import (
	"strings"

	"github.com/invopop/validation"
	"github.com/invopop/validation/is"
)

var (
	ErrUserUsernameRequired  = validation.NewError("required", "username is required")
	ErrInvalidUsernameLength = validation.NewError("invalid_length", "username must be between 3 and 30 characters")

	ErrUserEmailRequired = validation.NewError("required", "email is required")
	ErrUserEmailInvalid  = validation.NewError("invalid", "the email address provided is invalid")

	ErrUserIdRequired = validation.NewError("required", "user ID is required")
	ErrUserIdInvalid  = validation.NewError("invalid", "the user ID provided is an invalid UUID format")
)

var (
	UserUsernameRules = []validation.Rule{
		validation.Required.ErrorObject(ErrUserUsernameRequired),
		validation.Length(3, 30).ErrorObject(ErrInvalidUsernameLength),
	}

	UserEmailRules = []validation.Rule{
		validation.Required.ErrorObject(ErrUserEmailRequired),
		is.Email.ErrorObject(ErrUserEmailInvalid),
	}

	UserIdRules = []validation.Rule{
		validation.Required.ErrorObject(ErrUserIdRequired),
		is.UUID.ErrorObject(ErrUserIdInvalid),
	}
)

func NormalizeUsername(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
func NormalizeEmail(s string) string    { return strings.ToLower(strings.TrimSpace(s)) }
