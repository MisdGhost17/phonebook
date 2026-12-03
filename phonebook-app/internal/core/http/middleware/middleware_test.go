package core_http_middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	core_logger "phonebook-app/phonebook-app/internal/core/logger"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestRequestLogger(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	log := &core_logger.Logger{Logger: zap.New(core)}
	handler := ChainMidlleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		core_logger.FromContext(r.Context()).Error("handler error")
		w.WriteHeader(http.StatusNoContent)
	}), RequestID(), Logger(log))
	request := httptest.NewRequest(http.MethodGet, "/api/contacts", nil)
	request.Header.Set("X-Request-Id", "test-request")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("X-Request-Id") != "test-request" {
		t.Fatalf("unexpected response: %v", response.Result())
	}
	entries := logs.All()
	if len(entries) != 2 {
		t.Fatalf("expected handler and completion logs, got %d", len(entries))
	}
	for _, entry := range entries {
		fields := entry.ContextMap()
		if fields["request_id"] != "test-request" || fields["method"] != "GET" || fields["path"] != "/api/contacts" {
			t.Fatalf("missing request context: %v", fields)
		}
	}
	if _, ok := entries[1].ContextMap()["duration"]; !ok {
		t.Fatal("missing request duration")
	}
}
