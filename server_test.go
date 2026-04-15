package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func Test_requestLogger(t *testing.T) {
	logBuffer := &bytes.Buffer{}

	logger := slog.New(slog.NewTextHandler(logBuffer, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Time(slog.TimeKey, time.Date(2023, 10, 1, 12, 34, 57, 0, time.UTC))
			}
			if a.Key == "request_id" || a.Key == "duration" ||
				a.Key == "request_body_bytes" || a.Key == "response_status" ||
				a.Key == "response_body_bytes" {
				return slog.Attr{}
			}
			return a
		},
	}))

	requestLoggerMiddleware := requestLogger(logger)
	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	loggedHandler := requestLoggerMiddleware(dummyHandler)

	req := httptest.NewRequest("GET", "http://localhost:8080/test?foo=bar", nil)
	rr := httptest.NewRecorder()
	loggedHandler.ServeHTTP(rr, req)

	const expectedLogString = `time=2023-10-01T12:34:57.000Z level=INFO msg="Served request" method=GET path=/test client_ip=192.0.2.x` + "\n"

	t.Run("Sample request", func(t *testing.T) {
		loggedString := logBuffer.String()
		if rr.Code != http.StatusOK {
			t.Errorf("got 200, want %d", rr.Code)
			return
		}

		if loggedString != expectedLogString {
			t.Errorf("got %s, want %s", loggedString, expectedLogString)
			return
		}
	})
}
