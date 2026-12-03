package phonebook_transport_http

import (
	"net/http"
)

func (h *PhoneBookHTTP) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context())
	if err != nil {
		failure(w, r, err)
		return
	}
	result := make([]PhoneBookResponse, 0, len(items))
	for _, p := range items {
		result = append(result, response(p))
	}
	write(w, r, 200, result)
}
