package httpapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/usecase"
	appmetrics "github.com/papaloopalous/trpo/pkg/metrics"
)

type testRepo struct {
	rooms    map[uuid.UUID]entity.Room
	bookings map[uuid.UUID]entity.Booking
}

func newTestRepo() *testRepo {
	return &testRepo{rooms: map[uuid.UUID]entity.Room{}, bookings: map[uuid.UUID]entity.Booking{}}
}

func (r *testRepo) CreateRoom(ctx context.Context, room entity.Room) error {
	_ = ctx
	r.rooms[room.ID] = room
	return nil
}

func (r *testRepo) GetRoom(ctx context.Context, id uuid.UUID) (entity.Room, error) {
	_ = ctx
	room, ok := r.rooms[id]
	if !ok {
		return entity.Room{}, errors.New("missing")
	}
	return room, nil
}

func (r *testRepo) ListRooms(ctx context.Context) ([]entity.Room, error) {
	_ = ctx
	rooms := make([]entity.Room, 0, len(r.rooms))
	for _, room := range r.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *testRepo) RoomExists(ctx context.Context, name string, building string, floor int) (bool, error) {
	_ = ctx
	for _, room := range r.rooms {
		if room.Name == name && room.Building == building && room.Floor == floor {
			return true, nil
		}
	}
	return false, nil
}

func (r *testRepo) CreateBooking(ctx context.Context, booking entity.Booking) error {
	_ = ctx
	r.bookings[booking.ID] = booking
	return nil
}

func (r *testRepo) GetBooking(ctx context.Context, id uuid.UUID) (entity.Booking, error) {
	_ = ctx
	booking, ok := r.bookings[id]
	if !ok {
		return entity.Booking{}, errors.New("missing")
	}
	return booking, nil
}

func (r *testRepo) ListBookings(ctx context.Context) ([]entity.Booking, error) {
	_ = ctx
	bookings := make([]entity.Booking, 0, len(r.bookings))
	for _, booking := range r.bookings {
		bookings = append(bookings, booking)
	}
	return bookings, nil
}

func (r *testRepo) UpdateBooking(ctx context.Context, booking entity.Booking) error {
	_ = ctx
	r.bookings[booking.ID] = booking
	return nil
}

func (r *testRepo) DeleteBooking(ctx context.Context, id uuid.UUID) error {
	_ = ctx
	if _, ok := r.bookings[id]; !ok {
		return errors.New("missing")
	}
	delete(r.bookings, id)
	return nil
}

func (r *testRepo) HasActiveOverlap(ctx context.Context, roomID uuid.UUID, startsAt time.Time, endsAt time.Time) (bool, error) {
	_ = ctx
	for _, booking := range r.bookings {
		if booking.RoomID == roomID && booking.Status == entity.BookingStatusActive && booking.Slot.StartsAt.Before(endsAt) && booking.Slot.EndsAt.After(startsAt) {
			return true, nil
		}
	}
	return false, nil
}

func TestRouterFlow(t *testing.T) {
	router := testRouter(t)

	roomBody := `{"name":"Лекционная","building":"Главный","floor":2,"capacity":40,"equipment":["доска"]}`
	roomResponse := doJSON(t, router, http.MethodPost, "/api/rooms/", roomBody, http.StatusCreated)
	roomID := extractID(t, roomResponse)
	doJSON(t, router, http.MethodPost, "/api/rooms/", roomBody, http.StatusConflict)
	doJSON(t, router, http.MethodGet, "/api/rooms/", "", http.StatusOK)

	startsAt := time.Date(2030, 5, 15, 10, 0, 0, 0, time.UTC).Format(time.RFC3339)
	endsAt := time.Date(2030, 5, 15, 11, 0, 0, 0, time.UTC).Format(time.RFC3339)
	bookingBody := `{"room_id":"` + roomID + `","title":"Семинар","organizer":"Иван","email":"ivan@example.com","participants":10,"starts_at":"` + startsAt + `","ends_at":"` + endsAt + `"}`
	bookingResponse := doJSON(t, router, http.MethodPost, "/api/bookings/", bookingBody, http.StatusCreated)
	bookingID := extractID(t, bookingResponse)
	doJSON(t, router, http.MethodGet, "/api/bookings/", "", http.StatusOK)
	doJSON(t, router, http.MethodGet, "/api/bookings/"+bookingID, "", http.StatusOK)
	doJSON(t, router, http.MethodPatch, "/api/bookings/"+bookingID+"/cancel", "", http.StatusOK)
	doJSON(t, router, http.MethodDelete, "/api/bookings/"+bookingID, "", http.StatusNoContent)
}

func TestRouterErrorsAndDocs(t *testing.T) {
	router := testRouter(t)

	doJSON(t, router, http.MethodGet, "/api/health", "", http.StatusOK)
	doJSON(t, router, http.MethodPost, "/api/rooms/", "{", http.StatusBadRequest)
	doJSON(t, router, http.MethodPost, "/api/rooms/", `{"name":"ab"}`, http.StatusBadRequest)
	doJSON(t, router, http.MethodPost, "/api/bookings/", "{", http.StatusBadRequest)
	doJSON(t, router, http.MethodGet, "/api/bookings/bad", "", http.StatusBadRequest)
	doJSON(t, router, http.MethodGet, "/api/bookings/"+uuid.NewString(), "", http.StatusNotFound)
	doJSON(t, router, http.MethodDelete, "/api/bookings/bad", "", http.StatusBadRequest)
	doJSON(t, router, http.MethodDelete, "/api/bookings/"+uuid.NewString(), "", http.StatusNotFound)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/openapi.yml", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "openapi") {
		t.Fatalf("unexpected openapi response: %d %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "SwaggerUIBundle") {
		t.Fatalf("unexpected swagger response: %d %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "http_requests_total") {
		t.Fatalf("unexpected metrics response: %d %s", response.Code, response.Body.String())
	}
}

func TestOpenAPIMissing(t *testing.T) {
	router := NewRouter(Dependencies{
		Service: testService(newTestRepo()),
		OpenAPI: filepath.Join(t.TempDir(), "missing.yml"),
	})
	doJSON(t, router, http.MethodGet, "/openapi.yml", "", http.StatusNotFound)
}

func TestMiddleware(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	metrics := appmetrics.NewRegistry()
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	wrapped := RequestLogger(logger)(RequestMetrics(metrics)(okHandler))
	response := httptest.NewRecorder()
	wrapped.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/x", nil))
	if response.Code != http.StatusCreated {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	panicHandler := Recoverer(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	response = httptest.NewRecorder()
	panicHandler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected panic status: %d", response.Code)
	}
}

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	openAPI := filepath.Join(dir, "openapi.yml")
	if err := os.WriteFile(openAPI, []byte("openapi: 3.0.3"), 0o644); err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}
	repo := newTestRepo()
	return NewRouter(Dependencies{
		Service: testService(repo),
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Metrics: appmetrics.NewRegistry(),
		OpenAPI: openAPI,
	})
}

func testService(repo *testRepo) *usecase.ClassroomFacade {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	return usecase.NewClassroomFacade(repo, repo, usecase.WithClock(func() time.Time { return now }))
}

func doJSON(t *testing.T, router http.Handler, method string, path string, body string, want int) string {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != want {
		t.Fatalf("%s %s expected %d, got %d: %s", method, path, want, response.Code, response.Body.String())
	}
	return response.Body.String()
}

func extractID(t *testing.T, body string) string {
	t.Helper()
	marker := `"id":"`
	start := strings.Index(body, marker)
	if start < 0 {
		t.Fatalf("id not found in %s", body)
	}
	start += len(marker)
	end := strings.Index(body[start:], `"`)
	if end < 0 {
		t.Fatalf("id end not found in %s", body)
	}
	return body[start : start+end]
}
