package phonebook_transport_http

import (
	"encoding/json"
	"errors"
	"net/http"

	core_errors "phonebook-app/phonebook-app/internal/core/errors"
	core_logger "phonebook-app/phonebook-app/internal/core/logger"

	"go.uber.org/zap"
)

func write(w http.ResponseWriter, r *http.Request, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		core_logger.FromContext(r.Context()).Error("encode response", zap.Error(err))
	}
}

func failure(w http.ResponseWriter, r *http.Request, err error) {
	status, message := 500, "Внутренняя ошибка сервера"
	switch {
	case errors.Is(err, core_errors.ErrNotFound):
		status, message = 404, "Контакт не найден"
	case errors.Is(err, core_errors.ErrConflict):
		status, message = 409, "Этот телефон уже используется"
	case errors.Is(err, core_errors.ErrValidation):
		status, message = 400, err.Error()
	default:
		core_logger.FromContext(r.Context()).Error("phonebook request failed", zap.Error(err))
	}
	write(w, r, status, map[string]string{"error": message})
}
