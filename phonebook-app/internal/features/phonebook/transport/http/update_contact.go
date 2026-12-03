package phonebook_transport_http

import (
	"net/http"
)

func (h *PhoneBookHTTP) Update(w http.ResponseWriter, r *http.Request) {
	d, ok := decode(w, r)
	if !ok {
		return
	}
	p, err := h.service.Update(r.Context(), d.model(r.PathValue("id")))
	if err != nil {
		failure(w, r, err)
		return
	}
	write(w, r, 200, response(p))
}
