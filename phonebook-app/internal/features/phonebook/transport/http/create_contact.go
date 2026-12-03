package phonebook_transport_http

import (
	"net/http"
)

func (h *PhoneBookHTTP) Create(w http.ResponseWriter, r *http.Request) {
	d, ok := decode(w, r)
	if !ok {
		return
	}
	p, err := h.service.Create(r.Context(), d.model(""))
	if err != nil {
		failure(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/contacts/"+p.UID)
	write(w, r, 201, response(p))
}
