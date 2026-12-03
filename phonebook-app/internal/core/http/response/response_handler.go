package core_http_response

import (
	"encoding/json"
	"net/http"

	core_logger "phonebook-app/phonebook-app/internal/core/logger"

	"go.uber.org/zap"
)

type ResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func NewResponseHandler(
	log *core_logger.Logger,
	rw http.ResponseWriter,
) *ResponseHandler {
	return &ResponseHandler{
		log: log,
		rw:  rw,
	}
}

func (h *ResponseHandler) ErrorResponse(
	status int,
	msg string,
) {
	h.rw.WriteHeader(status)
	if err := json.NewEncoder(h.rw).Encode(msg); err != nil {
		h.log.Error("error response encode json", zap.Error(err))

		return
	}
}

func (h *ResponseHandler) WriteJSON(
	status int,
	dest any,
) {
	h.rw.WriteHeader(status)
	if err := json.NewEncoder(h.rw).Encode(dest); err != nil {
		h.log.Error("writeJSON response encode", zap.Error(err))

		return
	}
}
