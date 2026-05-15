package usecase

import (
	"context"
	"errors"

	"github.com/papaloopalous/trpo/internal/domain/service"
)

var (
	ErrOutsideWorkingHours = errors.New("booking must fit working hours")
	ErrCapacityExceeded    = errors.New("participants exceed room capacity")
	ErrRoomBusy            = errors.New("room is already booked for this time")
)

type WorkingHoursPolicy struct {
	StartHour int
	EndHour   int
}

func (p WorkingHoursPolicy) Validate(ctx context.Context, draft service.BookingDraft) error {
	_ = ctx
	start := draft.Slot.StartsAt
	end := draft.Slot.EndsAt
	if start.Hour() < p.StartHour {
		return ErrOutsideWorkingHours
	}
	if end.Hour() > p.EndHour || end.Hour() == p.EndHour && (end.Minute() > 0 || end.Second() > 0 || end.Nanosecond() > 0) {
		return ErrOutsideWorkingHours
	}
	return nil
}

type CapacityPolicy struct{}

func (CapacityPolicy) Validate(ctx context.Context, draft service.BookingDraft) error {
	_ = ctx
	if !draft.Room.CanHost(draft.Participants) {
		return ErrCapacityExceeded
	}
	return nil
}

type ConflictPolicy struct {
	Bookings service.BookingRepository
}

func (p ConflictPolicy) Validate(ctx context.Context, draft service.BookingDraft) error {
	exists, err := p.Bookings.HasActiveOverlap(ctx, draft.Room.ID, draft.Slot.StartsAt, draft.Slot.EndsAt)
	if err != nil {
		return err
	}
	if exists {
		return ErrRoomBusy
	}
	return nil
}

func DefaultPolicies(bookings service.BookingRepository) []service.BookingPolicy {
	return []service.BookingPolicy{
		WorkingHoursPolicy{StartHour: 8, EndHour: 22},
		CapacityPolicy{},
		ConflictPolicy{Bookings: bookings},
	}
}
