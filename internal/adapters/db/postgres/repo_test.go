package postgres

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/papaloopalous/trpo/internal/domain/entity"
)

type fakeScanner struct {
	values []any
	err    error
}

func (s fakeScanner) Scan(dest ...any) error {
	if s.err != nil {
		return s.err
	}
	for i, value := range s.values {
		switch target := dest[i].(type) {
		case *uuid.UUID:
			*target = value.(uuid.UUID)
		case *string:
			*target = value.(string)
		case *int:
			*target = value.(int)
		case *[]byte:
			*target = value.([]byte)
		case *time.Time:
			*target = value.(time.Time)
		case *entity.BookingStatus:
			*target = value.(entity.BookingStatus)
		}
	}
	return nil
}

func TestScanRoom(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	id := uuid.New()
	room, err := scanRoom(fakeScanner{values: []any{id, "Лекционная", "Главный", 2, 40, []byte(`["доска"]`), now, now}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.ID != id || len(room.Equipment) != 1 {
		t.Fatalf("unexpected room: %+v", room)
	}

	if _, err := scanRoom(fakeScanner{err: sql.ErrNoRows}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if _, err := scanRoom(fakeScanner{err: errors.New("scan")}); err == nil {
		t.Fatal("expected scan error")
	}
	if _, err := scanRoom(fakeScanner{values: []any{id, "Лекционная", "Главный", 2, 40, []byte(`bad`), now, now}}); err == nil {
		t.Fatal("expected json error")
	}
}

func TestScanBooking(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	id := uuid.New()
	roomID := uuid.New()
	booking, err := scanBooking(fakeScanner{values: []any{
		id, roomID, "Семинар", "Иван", "ivan@example.com", 10,
		now.Add(time.Hour), now.Add(2 * time.Hour), entity.BookingStatusActive, now, now,
	}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if booking.ID != id || booking.RoomID != roomID || booking.Organizer.Email != "ivan@example.com" {
		t.Fatalf("unexpected booking: %+v", booking)
	}
	if _, err := scanBooking(fakeScanner{err: sql.ErrNoRows}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if _, err := scanBooking(fakeScanner{err: errors.New("scan")}); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestEquipmentJSON(t *testing.T) {
	raw, err := equipmentToJSON([]entity.Equipment{{Name: "доска"}, {Name: "проектор"}})
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	items, err := equipmentFromJSON(raw)
	if err != nil {
		t.Fatalf("unexpected unmarshal error: %v", err)
	}
	if len(items) != 2 || items[0].Name != "доска" {
		t.Fatalf("unexpected equipment: %+v", items)
	}
	empty, err := equipmentFromJSON(nil)
	if err != nil || empty != nil {
		t.Fatalf("unexpected empty equipment: %+v %v", empty, err)
	}
	if bookingSelect() == "" {
		t.Fatal("expected select query")
	}
}

func TestIsUniqueViolation(t *testing.T) {
	if !isUniqueViolation(&pgconn.PgError{Code: "23505"}) {
		t.Fatal("expected unique violation")
	}
	if isUniqueViolation(errors.New("plain")) {
		t.Fatal("unexpected unique violation")
	}
}
