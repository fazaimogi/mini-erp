package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func performHealth(t *testing.T, ping PingFunc) (int, map[string]string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/health", NewHealthHandler(ping).Health)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON body %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func TestHealthReturnsOKWhenDatabaseIsUp(t *testing.T) {
	code, body := performHealth(t, func(context.Context) error { return nil })

	if code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", code, http.StatusOK)
	}
	if body["status"] != "ok" || body["database"] != "up" {
		t.Fatalf("body = %v, want status=ok database=up", body)
	}
}

func TestHealthReturns503WhenDatabaseIsDown(t *testing.T) {
	code, body := performHealth(t, func(context.Context) error { return errors.New("connection refused") })

	if code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", code, http.StatusServiceUnavailable)
	}
	if body["status"] != "unhealthy" || body["database"] != "down" {
		t.Fatalf("body = %v, want status=unhealthy database=down", body)
	}
}

func TestHealthPingReceivesDeadline(t *testing.T) {
	performHealth(t, func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("ping context has no deadline")
		}
		return nil
	})
}
