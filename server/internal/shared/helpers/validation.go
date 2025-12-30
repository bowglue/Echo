package helpers

import "github.com/go-playground/validator/v10"

var Validate = validator.New()

func MapErrors(
	err error,
	mapping map[string]map[string]error,
	defaultErr error,
) error {
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return defaultErr
	}

	for _, fe := range validationErrors {
		if fieldRules, ok := mapping[fe.Field()]; ok {
			if domainErr, ok := fieldRules[fe.Tag()]; ok {
				return domainErr
			}
		}
	}

	return defaultErr
}
