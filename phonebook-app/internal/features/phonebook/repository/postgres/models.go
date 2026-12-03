package phonebook_repository_postgres

import domain "phonebook-app/phonebook-app/internal/core/domain"

type PhoneBookModel struct {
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

func (m PhoneBookModel) domain() domain.PhoneBook {
	return domain.PhoneBook{
		UID:       m.UID,
		Fam:       m.Fam,
		Name:      m.Name,
		Otc:       m.Otc,
		Street:    m.Street,
		Building:  m.Building,
		BuildingK: m.BuildingK,
		Appr:      m.Appr,
		Telephone: m.Telephone,
	}
}
