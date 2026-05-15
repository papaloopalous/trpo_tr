package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/domain/service"
	appmetrics "github.com/papaloopalous/trpo/pkg/metrics"
)

type BookingService struct {
	rooms    service.RoomRepository
	bookings service.BookingRepository
	policies []service.BookingPolicy
	now      func() time.Time
	metrics  *appmetrics.Registry
}

type Option func(*BookingService)

func NewBookingService(rooms service.RoomRepository, bookings service.BookingRepository, options ...Option) *BookingService {
	service := &BookingService{
		rooms:    rooms,
		bookings: bookings,
		policies: DefaultPolicies(bookings),
		now:      func() time.Time { return time.Now().UTC() },
	}
	for _, option := range options {
		option(service)
	}
	return service
}

func WithClock(now func() time.Time) Option {
	return func(service *BookingService) {
		service.now = now
	}
}

func WithPolicies(policies []service.BookingPolicy) Option {
	return func(service *BookingService) {
		service.policies = policies
	}
}

func WithMetrics(metrics *appmetrics.Registry) Option {
	return func(service *BookingService) {
		service.metrics = metrics
	}
}

func (s *BookingService) CreateRoom(ctx context.Context, input CreateRoomInput) (entity.Room, error) {
	room, err := entity.NewRoom(input.Name, input.Building, input.Floor, input.Capacity, input.Equipment, s.now())
	if err != nil {
		return entity.Room{}, Validation(err.Error())
	}
	exists, err := s.rooms.RoomExists(ctx, room.Name, room.Building, room.Floor)
	if err != nil {
		return entity.Room{}, Internal(err)
	}
	if exists {
		return entity.Room{}, Conflict(service.ErrDuplicateRoom.Error())
	}
	if err := s.rooms.CreateRoom(ctx, *room); err != nil {
		if errors.Is(err, service.ErrDuplicateRoom) {
			return entity.Room{}, Conflict(service.ErrDuplicateRoom.Error())
		}
		return entity.Room{}, Internal(err)
	}
	if s.metrics != nil {
		s.metrics.IncRooms()
	}
	return *room, nil
}

func (s *BookingService) ListRooms(ctx context.Context) ([]entity.Room, error) {
	rooms, err := s.rooms.ListRooms(ctx)
	if err != nil {
		return nil, Internal(err)
	}
	return rooms, nil
}

func (s *BookingService) CreateBooking(ctx context.Context, input CreateBookingInput) (entity.Booking, error) {
	roomID, err := uuid.Parse(input.RoomID)
	if err != nil {
		return entity.Booking{}, Validation("room id is invalid")
	}
	room, err := s.rooms.GetRoom(ctx, roomID)
	if err != nil {
		return entity.Booking{}, NotFound("room not found")
	}
	organizer, err := entity.NewUser(input.Organizer, input.Email)
	if err != nil {
		return entity.Booking{}, Validation(err.Error())
	}
	slot, err := entity.NewTimeSlot(input.StartsAt, input.EndsAt, s.now())
	if err != nil {
		return entity.Booking{}, Validation(err.Error())
	}
	draft := service.BookingDraft{
		Room:         room,
		Slot:         slot,
		Participants: input.Participants,
	}
	for _, policy := range s.policies {
		if err := policy.Validate(ctx, draft); err != nil {
			if errors.Is(err, ErrRoomBusy) {
				return entity.Booking{}, Conflict(err.Error())
			}
			if errors.Is(err, ErrOutsideWorkingHours) || errors.Is(err, ErrCapacityExceeded) {
				return entity.Booking{}, Validation(err.Error())
			}
			return entity.Booking{}, Internal(err)
		}
	}
	booking, err := entity.NewBooking(room.ID, input.Title, organizer, input.Participants, slot, s.now())
	if err != nil {
		return entity.Booking{}, Validation(err.Error())
	}
	if err := s.bookings.CreateBooking(ctx, *booking); err != nil {
		return entity.Booking{}, Internal(err)
	}
	if s.metrics != nil {
		s.metrics.IncBookings()
	}
	return *booking, nil
}

func (s *BookingService) ListBookings(ctx context.Context) ([]entity.Booking, error) {
	bookings, err := s.bookings.ListBookings(ctx)
	if err != nil {
		return nil, Internal(err)
	}
	return bookings, nil
}

func (s *BookingService) GetBooking(ctx context.Context, id string) (entity.Booking, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return entity.Booking{}, Validation("booking id is invalid")
	}
	booking, err := s.bookings.GetBooking(ctx, parsed)
	if err != nil {
		return entity.Booking{}, NotFound("booking not found")
	}
	return booking, nil
}

func (s *BookingService) CancelBooking(ctx context.Context, id string) (entity.Booking, error) {
	booking, err := s.GetBooking(ctx, id)
	if err != nil {
		return entity.Booking{}, err
	}
	if err := booking.Cancel(s.now()); err != nil {
		return entity.Booking{}, Validation(err.Error())
	}
	if err := s.bookings.UpdateBooking(ctx, booking); err != nil {
		return entity.Booking{}, Internal(err)
	}
	return booking, nil
}

func (s *BookingService) DeleteBooking(ctx context.Context, id string) error {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return Validation("booking id is invalid")
	}
	if err := s.bookings.DeleteBooking(ctx, parsed); err != nil {
		return NotFound("booking not found")
	}
	return nil
}
