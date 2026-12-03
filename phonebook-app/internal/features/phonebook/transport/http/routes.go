package phonebook_transport_http

import (
	"net/http"
	core_http_server "phonebook-app/phonebook-app/internal/core/http/server"
)

func (h *PhoneBookHTTP) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{Method: "GET", Path: "/api/contacts", Handler: http.HandlerFunc(h.List)},
		{Method: "GET", Path: "/api/contacts/{id}", Handler: http.HandlerFunc(h.Get)},
		{Method: "POST", Path: "/api/contacts", Handler: http.HandlerFunc(h.Create)},
		{Method: "PUT", Path: "/api/contacts/{id}", Handler: http.HandlerFunc(h.Update)},
		{Method: "DELETE", Path: "/api/contacts/{id}", Handler: http.HandlerFunc(h.Delete)},
	}
}
