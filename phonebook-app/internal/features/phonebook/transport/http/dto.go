package phonebook_transport_http

import domain "phonebook-app/phonebook-app/internal/core/domain"

type PhoneBookRequest struct {
	Fam       string `json:"fam"`
	Name      string `json:"name"`
	Otc       string `json:"otc"`
	Street    string `json:"street"`
	Building  string `json:"building"`
	BuildingK string `json:"building_k"`
	Appr      int    `json:"appr"`
	Telephone string `json:"tel"`
}

type PhoneBookResponse struct {
	UID string `json:"uid"`
	PhoneBookRequest
}

func (d PhoneBookRequest) model(id string) domain.PhoneBook {
	return domain.PhoneBook{
		UID:       id,
		Fam:       d.Fam,
		Name:      d.Name,
		Otc:       d.Otc,
		Street:    d.Street,
		Building:  d.Building,
		BuildingK: d.BuildingK,
		Appr:      d.Appr,
		Telephone: d.Telephone,
	}
}

func response(p domain.PhoneBook) PhoneBookResponse {
	return PhoneBookResponse{
		UID: p.UID,
		PhoneBookRequest: PhoneBookRequest{
			Fam:       p.Fam,
			Name:      p.Name,
			Otc:       p.Otc,
			Street:    p.Street,
			Building:  p.Building,
			BuildingK: p.BuildingK,
			Appr:      p.Appr,
			Telephone: p.Telephone,
		},
	}
}
