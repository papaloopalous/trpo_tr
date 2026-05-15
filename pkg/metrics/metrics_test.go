package metrics

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRegistry(t *testing.T) {
	registry := NewRegistry()
	registry.IncRooms()
	registry.IncBookings()
	registry.ObserveRequest("GET", "/api/health", 200, 10*time.Millisecond)

	request := httptest.NewRequest("GET", "/metrics", nil)
	response := httptest.NewRecorder()
	registry.Handler().ServeHTTP(response, request)

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	text := string(body)
	for _, want := range []string{"http_requests_total", "rooms_created_total", "bookings_created_total"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected metric %s in %s", want, text)
		}
	}
}
