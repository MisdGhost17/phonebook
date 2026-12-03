package core_domain

import (
	"errors"
	"strings"
	"testing"

	core_errors "phonebook-app/phonebook-app/internal/core/errors"
)

func TestValidation(t *testing.T) {
	valid := PhoneBook{
		Fam:       " Иванов ",
		Name:      "Иван",
		Telephone: "+7 (999) 123-45-67",
	}

	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}

	if valid.Fam != "Иванов" {
		t.Fatal("name is not trimmed")
	}

	for _, test := range []struct {
		name   string
		change func(*PhoneBook)
	}{
		{"empty name", func(p *PhoneBook) { p.Name = " " }},
		{"long surname", func(p *PhoneBook) { p.Fam = strings.Repeat("Я", 26) }},
		{"negative apartment", func(p *PhoneBook) { p.Appr = -1 }},
		{"invalid telephone", func(p *PhoneBook) { p.Telephone = "abc" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := valid
			test.change(&p)
			if !errors.Is(p.Validate(), core_errors.ErrValidation) {
				t.Fatal("expected validation error")
			}
		})
	}
}
