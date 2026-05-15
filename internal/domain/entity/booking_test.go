package entity

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewRoom(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	room, err := NewRoom("  Лекционная 204  ", " Главный ", 2, 40, []string{" проектор ", "", "доска"}, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Name != "Лекционная 204" || room.Building != "Главный" || len(room.Equipment) != 2 {
		t.Fatalf("room was not normalized: %+v", room)
	}
	if room.ID == uuid.Nil || !room.CreatedAt.Equal(now) || !room.UpdatedAt.Equal(now) {
		t.Fatalf("base entity was not filled: %+v", room.BaseEntity)
	}

	_, err = NewRoom("ab", "Главный", 2, 40, nil, now)
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestRoomValidate(t *testing.T) {
	valid := Room{Name: "Кабинет", Building: "Главный", Floor: 1, Capacity: 20}
	cases := []struct {
		name string
		room Room
	}{
		{name: "name", room: Room{Name: "ab", Building: "Главный", Floor: 1, Capacity: 20}},
		{name: "building", room: Room{Name: "Кабинет", Building: "", Floor: 1, Capacity: 20}},
		{name: "floor", room: Room{Name: "Кабинет", Building: "Главный", Floor: 51, Capacity: 20}},
		{name: "capacity", room: Room{Name: "Кабинет", Building: "Главный", Floor: 1, Capacity: 0}},
		{name: "equipment count", room: Room{Name: "Кабинет", Building: "Главный", Floor: 1, Capacity: 20, Equipment: manyEquipment(21, "камера")}},
		{name: "equipment name", room: Room{Name: "Кабинет", Building: "Главный", Floor: 1, Capacity: 20, Equipment: []Equipment{{Name: strings.Repeat("а", 41)}}}},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.room.Validate(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestRoomCanHost(t *testing.T) {
	room := Room{Capacity: 10}
	if !room.CanHost(10) {
		t.Fatal("expected room to host participants")
	}
	if room.CanHost(0) || room.CanHost(11) {
		t.Fatal("expected room to reject participants")
	}
}

func TestNewUser(t *testing.T) {
	user, err := NewUser(" Иван ", " ivan@example.com ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Name != "Иван" || user.Email != "ivan@example.com" {
		t.Fatalf("user was not normalized: %+v", user)
	}

	cases := []struct {
		name  string
		input User
	}{
		{name: "name", input: User{Person: Person{Name: "a"}, Contact: Contact{Email: "ivan@example.com"}}},
		{name: "email length", input: User{Person: Person{Name: "Иван"}, Contact: Contact{Email: "a@b"}}},
		{name: "email format", input: User{Person: Person{Name: "Иван"}, Contact: Contact{Email: "invalid-email"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewUser(tc.input.Name, tc.input.Email)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestNewTimeSlot(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	slot, err := NewTimeSlot(now.Add(time.Hour), now.Add(2*time.Hour), now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slot.StartsAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("unexpected slot: %+v", slot)
	}

	if _, err := NewTimeSlot(now.Add(-time.Minute), now.Add(time.Hour), now); err == nil {
		t.Fatal("expected past error")
	}
	if _, err := NewTimeSlot(now.Add(time.Hour), now.Add(time.Hour+time.Minute), now); err == nil {
		t.Fatal("expected duration error")
	}
}

func TestBooking(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	user, err := NewUser("Иван", "ivan@example.com")
	if err != nil {
		t.Fatalf("unexpected user error: %v", err)
	}
	slot, err := NewTimeSlot(now.Add(time.Hour), now.Add(2*time.Hour), now)
	if err != nil {
		t.Fatalf("unexpected slot error: %v", err)
	}
	booking, err := NewBooking(uuid.New(), "Семинар", user, 12, slot, now)
	if err != nil {
		t.Fatalf("unexpected booking error: %v", err)
	}
	if !booking.IsActive() {
		t.Fatal("expected booking to be active")
	}
	if err := booking.Cancel(now.Add(time.Minute)); err != nil {
		t.Fatalf("unexpected cancel error: %v", err)
	}
	if booking.IsActive() {
		t.Fatal("expected booking to be inactive")
	}
	if err := booking.Cancel(now.Add(2 * time.Minute)); err == nil {
		t.Fatal("expected repeated cancel error")
	}

	completable, err := NewBooking(uuid.New(), "Лекция", user, 10, slot, now)
	if err != nil {
		t.Fatalf("unexpected booking error: %v", err)
	}
	if err := completable.Complete(now.Add(time.Minute)); err != nil {
		t.Fatalf("unexpected complete error: %v", err)
	}
	if err := completable.Complete(now.Add(2 * time.Minute)); err == nil {
		t.Fatal("expected repeated complete error")
	}

	_, err = NewBooking(uuid.Nil, "Семинар", user, 12, slot, now)
	if err == nil {
		t.Fatal("expected constructor validation error")
	}
}

func TestBookingValidate(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	user, _ := NewUser("Иван", "ivan@example.com")
	slot := TimeSlot{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}
	valid := Booking{RoomID: uuid.New(), Title: "Семинар", Organizer: user, Participants: 10, Slot: slot, Status: BookingStatusActive}
	cases := []struct {
		name    string
		booking Booking
	}{
		{name: "room", booking: Booking{RoomID: uuid.Nil, Title: "Семинар", Organizer: user, Participants: 10, Slot: slot, Status: BookingStatusActive}},
		{name: "title", booking: Booking{RoomID: uuid.New(), Title: "ab", Organizer: user, Participants: 10, Slot: slot, Status: BookingStatusActive}},
		{name: "participants", booking: Booking{RoomID: uuid.New(), Title: "Семинар", Organizer: user, Participants: 0, Slot: slot, Status: BookingStatusActive}},
		{name: "duration", booking: Booking{RoomID: uuid.New(), Title: "Семинар", Organizer: user, Participants: 10, Slot: TimeSlot{StartsAt: now, EndsAt: now.Add(time.Minute)}, Status: BookingStatusActive}},
		{name: "status", booking: Booking{RoomID: uuid.New(), Title: "Семинар", Organizer: user, Participants: 10, Slot: slot, Status: "bad"}},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.booking.Validate(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func manyEquipment(count int, name string) []Equipment {
	items := make([]Equipment, 0, count)
	for range count {
		items = append(items, Equipment{Name: name})
	}
	return items
}
