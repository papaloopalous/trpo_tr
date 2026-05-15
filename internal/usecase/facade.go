package usecase

import (
	"context"

	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/domain/service"
)

type ClassroomFacade struct {
	bookings *BookingService
}

func NewClassroomFacade(rooms service.RoomRepository, bookings service.BookingRepository, options ...Option) *ClassroomFacade {
	return &ClassroomFacade{bookings: NewBookingService(rooms, bookings, options...)}
}

func (f *ClassroomFacade) CreateRoom(ctx context.Context, input CreateRoomInput) (entity.Room, error) {
	return f.bookings.CreateRoom(ctx, input)
}

func (f *ClassroomFacade) ListRooms(ctx context.Context) ([]entity.Room, error) {
	return f.bookings.ListRooms(ctx)
}

func (f *ClassroomFacade) CreateBooking(ctx context.Context, input CreateBookingInput) (entity.Booking, error) {
	return f.bookings.CreateBooking(ctx, input)
}

func (f *ClassroomFacade) ListBookings(ctx context.Context) ([]entity.Booking, error) {
	return f.bookings.ListBookings(ctx)
}

func (f *ClassroomFacade) GetBooking(ctx context.Context, id string) (entity.Booking, error) {
	return f.bookings.GetBooking(ctx, id)
}

func (f *ClassroomFacade) CancelBooking(ctx context.Context, id string) (entity.Booking, error) {
	return f.bookings.CancelBooking(ctx, id)
}

func (f *ClassroomFacade) DeleteBooking(ctx context.Context, id string) error {
	return f.bookings.DeleteBooking(ctx, id)
}
