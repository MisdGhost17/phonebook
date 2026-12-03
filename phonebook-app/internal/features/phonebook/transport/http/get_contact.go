package phonebook_transport_http

import (
	"net/http"
)

func (h *PhoneBookHTTP) Get(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		failure(w, r, err)
		return
	}
	write(w, r, 200, response(p))
}
