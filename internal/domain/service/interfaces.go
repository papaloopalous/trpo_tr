package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/papaloopalous/trpo/internal/domain/entity"
)

var ErrDuplicateRoom = errors.New("room already exists")

type RoomRepository interface {
	CreateRoom(ctx context.Context, room entity.Room) error
	GetRoom(ctx context.Context, id uuid.UUID) (entity.Room, error)
	ListRooms(ctx context.Context) ([]entity.Room, error)
	RoomExists(ctx context.Context, name string, building string, floor int) (bool, error)
}

type BookingRepository interface {
	CreateBooking(ctx context.Context, booking entity.Booking) error
	GetBooking(ctx context.Context, id uuid.UUID) (entity.Booking, error)
	ListBookings(ctx context.Context) ([]entity.Booking, error)
	UpdateBooking(ctx context.Context, booking entity.Booking) error
	DeleteBooking(ctx context.Context, id uuid.UUID) error
	HasActiveOverlap(ctx context.Context, roomID uuid.UUID, startsAt time.Time, endsAt time.Time) (bool, error)
}

type BookingPolicy interface {
	Validate(ctx context.Context, draft BookingDraft) error
}

type BookingDraft struct {
	Room         entity.Room
	Slot         entity.TimeSlot
	Participants int
}
