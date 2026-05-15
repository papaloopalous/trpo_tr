package usecase

import "time"

type CreateRoomInput struct {
	Name      string
	Building  string
	Floor     int
	Capacity  int
	Equipment []string
}

type CreateBookingInput struct {
	RoomID       string
	Title        string
	Organizer    string
	Email        string
	Participants int
	StartsAt     time.Time
	EndsAt       time.Time
}
