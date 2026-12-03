package phonebook_transport_http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

func decode(w http.ResponseWriter, r *http.Request) (PhoneBookRequest, bool) {
	var d PhoneBookRequest
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		write(w, r, 415, map[string]string{"error": "Ожидается application/json"})
		return d, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&d)
	if err == nil {
		var extra any
		if decoder.Decode(&extra) != io.EOF {
			err = errors.New("extra JSON")
		}
	}
	if err != nil {
		write(w, r, 400, map[string]string{"error": "Некорректный JSON или слишком большой запрос"})
		return d, false
	}
	return d, true
}
