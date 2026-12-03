package core_domain

import (
	"fmt"
	"strings"
	"unicode/utf8"

	core_errors "phonebook-app/phonebook-app/internal/core/errors"
)

type PhoneBook struct {
	UID       string
	Fam       string
	Name      string
	Otc       string
	Street    string
	Building  string
	BuildingK string
	Appr      int
	Telephone string
}

func (p *PhoneBook) Validate() error {
	fields := []struct {
		name     string
		value    *string
		max      int
		required bool
	}{
		{"fam", &p.Fam, 25, true},
		{"name", &p.Name, 25, true},
		{"otc", &p.Otc, 25, false},
		{"street", &p.Street, 25, false},
		{"building", &p.Building, 10, false},
		{"building_k", &p.BuildingK, 10, false},
		{"tel", &p.Telephone, 20, true},
	}
	for _, f := range fields {
		*f.value = strings.TrimSpace(*f.value)
		if (f.required && *f.value == "") || utf8.RuneCountInString(*f.value) > f.max {
			return fmt.Errorf(
				"%w: %s (required=%t, max=%d)",
				core_errors.ErrValidation,
				f.name,
				f.required,
				f.max,
			)
		}
	}

	digits := 0
	for i, c := range p.Telephone {
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '+' && i == 0 {
			continue
		}
		if strings.ContainsRune(" ()-", c) {
			continue
		}
		return fmt.Errorf("%w: tel contains invalid characters", core_errors.ErrValidation)
	}

	if digits < 3 || digits > 15 {
		return fmt.Errorf("%w: tel must contain 3–15 digits", core_errors.ErrValidation)
	}

	if p.Appr < 0 || p.Appr > 2147483647 {
		return fmt.Errorf("%w: appr must be between 0 and 2147483647", core_errors.ErrValidation)
	}

	return nil
}
