package phonebook_service

import (
	"fmt"
	"strconv"

	core_errors "phonebook-app/phonebook-app/internal/core/errors"
)

func validID(id string) error {
	n, err := strconv.ParseInt(id, 10, 32)
	if err != nil || n <= 0 {
		return fmt.Errorf("%w: invalid uid", core_errors.ErrValidation)
	}
	return nil
}
