package helpers

import (
	"database/sql"
	"errors"
)

func ValidateRecordFound(err error, notFoundErr error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return notFoundErr
	}
	return err
}
