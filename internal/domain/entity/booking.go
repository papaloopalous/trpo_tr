package entity

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

type BaseEntity struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Equipment struct {
	Name string `json:"name"`
}

type Room struct {
	BaseEntity
	Name      string      `json:"name"`
	Building  string      `json:"building"`
	Floor     int         `json:"floor"`
	Capacity  int         `json:"capacity"`
	Equipment []Equipment `json:"equipment"`
}

type Person struct {
	Name string `json:"name"`
}

type Contact struct {
	Email string `json:"email"`
}

type User struct {
	Person
	Contact
}

type TimeSlot struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

type BookingStatus string

const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusCompleted BookingStatus = "completed"
)

type Booking struct {
	BaseEntity
	RoomID       uuid.UUID     `json:"room_id"`
	Title        string        `json:"title"`
	Organizer    User          `json:"organizer"`
	Participants int           `json:"participants"`
	Slot         TimeSlot      `json:"slot"`
	Status       BookingStatus `json:"status"`
}

func NewRoom(name string, building string, floor int, capacity int, equipment []string, now time.Time) (*Room, error) {
	room := &Room{
		BaseEntity: BaseEntity{ID: uuid.New(), CreatedAt: now, UpdatedAt: now},
		Name:       strings.TrimSpace(name),
		Building:   strings.TrimSpace(building),
		Floor:      floor,
		Capacity:   capacity,
	}
	for _, item := range equipment {
		clean := strings.TrimSpace(item)
		if clean != "" {
			room.Equipment = append(room.Equipment, Equipment{Name: clean})
		}
	}
	if err := room.Validate(); err != nil {
		return nil, err
	}
	return room, nil
}

func (r Room) Validate() error {
	if len(r.Name) < 3 || len(r.Name) > 80 {
		return errors.New("room name must be from 3 to 80 characters")
	}
	if len(r.Building) < 1 || len(r.Building) > 60 {
		return errors.New("building must be from 1 to 60 characters")
	}
	if r.Floor < -2 || r.Floor > 50 {
		return errors.New("floor must be from -2 to 50")
	}
	if r.Capacity < 1 || r.Capacity > 300 {
		return errors.New("capacity must be from 1 to 300")
	}
	if len(r.Equipment) > 20 {
		return errors.New("equipment list must contain no more than 20 items")
	}
	for _, item := range r.Equipment {
		if len(item.Name) < 1 || len(item.Name) > 40 {
			return errors.New("equipment name must be from 1 to 40 characters")
		}
	}
	return nil
}

func (r Room) CanHost(participants int) bool {
	return participants > 0 && participants <= r.Capacity
}

func NewUser(name string, email string) (User, error) {
	user := User{
		Person:  Person{Name: strings.TrimSpace(name)},
		Contact: Contact{Email: strings.TrimSpace(email)},
	}
	if len(user.Name) < 2 || len(user.Name) > 80 {
		return User{}, errors.New("organizer name must be from 2 to 80 characters")
	}
	if len(user.Email) < 5 || len(user.Email) > 120 {
		return User{}, errors.New("organizer email must be from 5 to 120 characters")
	}
	if _, err := mail.ParseAddress(user.Email); err != nil {
		return User{}, errors.New("organizer email is invalid")
	}
	return user, nil
}

func NewTimeSlot(startsAt time.Time, endsAt time.Time, now time.Time) (TimeSlot, error) {
	slot := TimeSlot{StartsAt: startsAt, EndsAt: endsAt}
	duration := endsAt.Sub(startsAt)
	if startsAt.Before(now) {
		return TimeSlot{}, errors.New("booking start must be in the future")
	}
	if duration < 30*time.Minute || duration > 8*time.Hour {
		return TimeSlot{}, errors.New("booking duration must be from 30 minutes to 8 hours")
	}
	return slot, nil
}

func NewBooking(roomID uuid.UUID, title string, organizer User, participants int, slot TimeSlot, now time.Time) (*Booking, error) {
	booking := &Booking{
		BaseEntity:   BaseEntity{ID: uuid.New(), CreatedAt: now, UpdatedAt: now},
		RoomID:       roomID,
		Title:        strings.TrimSpace(title),
		Organizer:    organizer,
		Participants: participants,
		Slot:         slot,
		Status:       BookingStatusActive,
	}
	if err := booking.Validate(); err != nil {
		return nil, err
	}
	return booking, nil
}

func (b Booking) Validate() error {
	if b.RoomID == uuid.Nil {
		return errors.New("room id is required")
	}
	if len(b.Title) < 3 || len(b.Title) > 120 {
		return errors.New("booking title must be from 3 to 120 characters")
	}
	if b.Participants < 1 || b.Participants > 300 {
		return errors.New("participants must be from 1 to 300")
	}
	if b.Slot.EndsAt.Sub(b.Slot.StartsAt) < 30*time.Minute {
		return errors.New("booking duration must be at least 30 minutes")
	}
	switch b.Status {
	case BookingStatusActive, BookingStatusCancelled, BookingStatusCompleted:
		return nil
	default:
		return errors.New("booking status is invalid")
	}
}

func (b *Booking) Cancel(now time.Time) error {
	if b.Status != BookingStatusActive {
		return errors.New("only active booking can be cancelled")
	}
	b.Status = BookingStatusCancelled
	b.UpdatedAt = now
	return nil
}

func (b *Booking) Complete(now time.Time) error {
	if b.Status != BookingStatusActive {
		return errors.New("only active booking can be completed")
	}
	b.Status = BookingStatusCompleted
	b.UpdatedAt = now
	return nil
}

func (b Booking) IsActive() bool {
	return b.Status == BookingStatusActive
}
