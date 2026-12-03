package phonebook_transport_http

import (
	"net/http"
)

func (h *PhoneBookHTTP) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), r.PathValue("id")); err != nil {
		failure(w, r, err)
		return
	}
	w.WriteHeader(204)
}
