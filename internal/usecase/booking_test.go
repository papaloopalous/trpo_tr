package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/domain/service"
	appmetrics "github.com/papaloopalous/trpo/pkg/metrics"
)

type memoryRepo struct {
	rooms       map[uuid.UUID]entity.Room
	bookings    map[uuid.UUID]entity.Booking
	overlap     bool
	createRoom  error
	getRoom     error
	roomExists  error
	listRooms   error
	createBook  error
	getBook     error
	listBooks   error
	updateBook  error
	deleteBook  error
	overlapBook error
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{rooms: map[uuid.UUID]entity.Room{}, bookings: map[uuid.UUID]entity.Booking{}}
}

func (r *memoryRepo) CreateRoom(ctx context.Context, room entity.Room) error {
	_ = ctx
	if r.createRoom != nil {
		return r.createRoom
	}
	r.rooms[room.ID] = room
	return nil
}

func (r *memoryRepo) GetRoom(ctx context.Context, id uuid.UUID) (entity.Room, error) {
	_ = ctx
	if r.getRoom != nil {
		return entity.Room{}, r.getRoom
	}
	room, ok := r.rooms[id]
	if !ok {
		return entity.Room{}, errors.New("missing")
	}
	return room, nil
}

func (r *memoryRepo) ListRooms(ctx context.Context) ([]entity.Room, error) {
	_ = ctx
	if r.listRooms != nil {
		return nil, r.listRooms
	}
	rooms := make([]entity.Room, 0, len(r.rooms))
	for _, room := range r.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *memoryRepo) RoomExists(ctx context.Context, name string, building string, floor int) (bool, error) {
	_ = ctx
	if r.roomExists != nil {
		return false, r.roomExists
	}
	for _, room := range r.rooms {
		if room.Name == name && room.Building == building && room.Floor == floor {
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryRepo) CreateBooking(ctx context.Context, booking entity.Booking) error {
	_ = ctx
	if r.createBook != nil {
		return r.createBook
	}
	r.bookings[booking.ID] = booking
	return nil
}

func (r *memoryRepo) GetBooking(ctx context.Context, id uuid.UUID) (entity.Booking, error) {
	_ = ctx
	if r.getBook != nil {
		return entity.Booking{}, r.getBook
	}
	booking, ok := r.bookings[id]
	if !ok {
		return entity.Booking{}, errors.New("missing")
	}
	return booking, nil
}

func (r *memoryRepo) ListBookings(ctx context.Context) ([]entity.Booking, error) {
	_ = ctx
	if r.listBooks != nil {
		return nil, r.listBooks
	}
	bookings := make([]entity.Booking, 0, len(r.bookings))
	for _, booking := range r.bookings {
		bookings = append(bookings, booking)
	}
	return bookings, nil
}

func (r *memoryRepo) UpdateBooking(ctx context.Context, booking entity.Booking) error {
	_ = ctx
	if r.updateBook != nil {
		return r.updateBook
	}
	r.bookings[booking.ID] = booking
	return nil
}

func (r *memoryRepo) DeleteBooking(ctx context.Context, id uuid.UUID) error {
	_ = ctx
	if r.deleteBook != nil {
		return r.deleteBook
	}
	delete(r.bookings, id)
	return nil
}

func (r *memoryRepo) HasActiveOverlap(ctx context.Context, roomID uuid.UUID, startsAt time.Time, endsAt time.Time) (bool, error) {
	_ = ctx
	_ = roomID
	_ = startsAt
	_ = endsAt
	if r.overlapBook != nil {
		return false, r.overlapBook
	}
	return r.overlap, nil
}

type errorPolicy struct {
	err error
}

func (p errorPolicy) Validate(ctx context.Context, draft service.BookingDraft) error {
	_ = ctx
	_ = draft
	return p.err
}

func TestErrors(t *testing.T) {
	messageErr := Validation("bad")
	if messageErr.Error() != "bad" || KindOf(messageErr) != KindValidation {
		t.Fatal("unexpected validation error")
	}
	wrapped := errors.New("db")
	internal := Internal(wrapped)
	if internal.Error() != "db" || !errors.Is(internal, wrapped) || KindOf(internal) != KindInternal {
		t.Fatal("unexpected internal error")
	}
	app := &AppError{Kind: KindConflict}
	if app.Error() != string(KindConflict) {
		t.Fatal("unexpected default message")
	}
	if KindOf(errors.New("plain")) != KindInternal {
		t.Fatal("unexpected plain error kind")
	}
	if NotFound("missing").Error() != "missing" || Conflict("busy").Error() != "busy" {
		t.Fatal("unexpected constructor message")
	}
}

func TestCreateRoom(t *testing.T) {
	now := fixedNow()
	repo := newMemoryRepo()
	metrics := appmetrics.NewRegistry()
	bookingService := NewBookingService(repo, repo, WithClock(func() time.Time { return now }), WithMetrics(metrics))

	room, err := bookingService.CreateRoom(context.Background(), CreateRoomInput{Name: "Лекционная", Building: "Главный", Floor: 2, Capacity: 40, Equipment: []string{"доска"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Name != "Лекционная" || len(repo.rooms) != 1 {
		t.Fatalf("room was not created: %+v", room)
	}

	_, err = bookingService.CreateRoom(context.Background(), CreateRoomInput{Name: "ab", Building: "Главный", Floor: 2, Capacity: 40})
	if KindOf(err) != KindValidation {
		t.Fatalf("expected validation error, got %v", err)
	}

	_, err = bookingService.CreateRoom(context.Background(), CreateRoomInput{Name: "Лекционная", Building: "Главный", Floor: 2, Capacity: 40})
	if KindOf(err) != KindConflict {
		t.Fatalf("expected conflict error, got %v", err)
	}

	repo.roomExists = errors.New("db")
	_, err = bookingService.CreateRoom(context.Background(), CreateRoomInput{Name: "Новая аудитория", Building: "Главный", Floor: 2, Capacity: 40})
	if KindOf(err) != KindInternal {
		t.Fatalf("expected exists internal error, got %v", err)
	}

	repo.roomExists = nil
	repo.createRoom = service.ErrDuplicateRoom
	_, err = bookingService.CreateRoom(context.Background(), CreateRoomInput{Name: "Другая аудитория", Building: "Главный", Floor: 2, Capacity: 40})
	if KindOf(err) != KindConflict {
		t.Fatalf("expected duplicate create conflict, got %v", err)
	}

	repo.createRoom = errors.New("db")
	_, err = bookingService.CreateRoom(context.Background(), CreateRoomInput{Name: "Третья аудитория", Building: "Главный", Floor: 2, Capacity: 40})
	if KindOf(err) != KindInternal {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestCreateRoomWithDefaultClock(t *testing.T) {
	repo := newMemoryRepo()
	service := NewBookingService(repo, repo)
	room, err := service.CreateRoom(context.Background(), CreateRoomInput{Name: "Кабинет", Building: "Главный", Floor: 1, Capacity: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.CreatedAt.IsZero() {
		t.Fatal("expected timestamp")
	}
}

func TestListRooms(t *testing.T) {
	repo := newMemoryRepo()
	service := NewBookingService(repo, repo)
	room := validRoom()
	repo.rooms[room.ID] = room

	rooms, err := service.ListRooms(context.Background())
	if err != nil || len(rooms) != 1 {
		t.Fatalf("unexpected list result: %v %+v", err, rooms)
	}
	repo.listRooms = errors.New("db")
	_, err = service.ListRooms(context.Background())
	if KindOf(err) != KindInternal {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestCreateBooking(t *testing.T) {
	now := fixedNow()
	repo := newMemoryRepo()
	room := validRoom()
	repo.rooms[room.ID] = room
	service := NewBookingService(repo, repo, WithClock(func() time.Time { return now }), WithMetrics(appmetrics.NewRegistry()))

	booking, err := service.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if booking.RoomID != room.ID || len(repo.bookings) != 1 {
		t.Fatalf("booking was not created: %+v", booking)
	}

	cases := []struct {
		name  string
		input CreateBookingInput
		kind  ErrorKind
	}{
		{name: "bad room id", input: validBookingInput(uuid.Nil, now), kind: KindValidation},
		{name: "bad user", input: withOrganizer(validBookingInput(room.ID, now), "a", "bad@example.com"), kind: KindValidation},
		{name: "bad slot", input: withSlot(validBookingInput(room.ID, now), now.Add(-time.Hour), now.Add(time.Hour)), kind: KindValidation},
		{name: "bad title", input: withTitle(validBookingInput(room.ID, now), "ab"), kind: KindValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.CreateBooking(context.Background(), tc.input)
			if KindOf(err) != tc.kind {
				t.Fatalf("expected %s, got %v", tc.kind, err)
			}
		})
	}
}

func TestCreateBookingRepositoryAndPolicyErrors(t *testing.T) {
	now := fixedNow()
	room := validRoom()

	repo := newMemoryRepo()
	repo.getRoom = errors.New("missing")
	bookingService := NewBookingService(repo, repo, WithClock(func() time.Time { return now }))
	_, err := bookingService.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if KindOf(err) != KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}

	repo = newMemoryRepo()
	repo.rooms[room.ID] = room
	repo.overlap = true
	bookingService = NewBookingService(repo, repo, WithClock(func() time.Time { return now }))
	_, err = bookingService.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if KindOf(err) != KindConflict {
		t.Fatalf("expected conflict, got %v", err)
	}

	bookingService = NewBookingService(repo, repo, WithClock(func() time.Time { return now }), WithPolicies([]service.BookingPolicy{errorPolicy{err: ErrCapacityExceeded}}))
	_, err = bookingService.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if KindOf(err) != KindValidation {
		t.Fatalf("expected validation, got %v", err)
	}

	bookingService = NewBookingService(repo, repo, WithClock(func() time.Time { return now }), WithPolicies([]service.BookingPolicy{errorPolicy{err: errors.New("policy")}}))
	_, err = bookingService.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if KindOf(err) != KindInternal {
		t.Fatalf("expected internal, got %v", err)
	}

	repo = newMemoryRepo()
	repo.rooms[room.ID] = room
	repo.createBook = errors.New("db")
	bookingService = NewBookingService(repo, repo, WithClock(func() time.Time { return now }))
	_, err = bookingService.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if KindOf(err) != KindInternal {
		t.Fatalf("expected internal create error, got %v", err)
	}
}

func TestListAndGetBookings(t *testing.T) {
	repo := newMemoryRepo()
	service := NewBookingService(repo, repo)
	booking := validBooking()
	repo.bookings[booking.ID] = booking

	bookings, err := service.ListBookings(context.Background())
	if err != nil || len(bookings) != 1 {
		t.Fatalf("unexpected list result: %v %+v", err, bookings)
	}
	got, err := service.GetBooking(context.Background(), booking.ID.String())
	if err != nil || got.ID != booking.ID {
		t.Fatalf("unexpected get result: %v %+v", err, got)
	}
	_, err = service.GetBooking(context.Background(), "bad")
	if KindOf(err) != KindValidation {
		t.Fatalf("expected validation, got %v", err)
	}
	repo.getBook = errors.New("missing")
	_, err = service.GetBooking(context.Background(), booking.ID.String())
	if KindOf(err) != KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
	repo.listBooks = errors.New("db")
	_, err = service.ListBookings(context.Background())
	if KindOf(err) != KindInternal {
		t.Fatalf("expected internal, got %v", err)
	}
}

func TestCancelBooking(t *testing.T) {
	now := fixedNow()
	repo := newMemoryRepo()
	service := NewBookingService(repo, repo, WithClock(func() time.Time { return now }))
	booking := validBooking()
	repo.bookings[booking.ID] = booking

	cancelled, err := service.CancelBooking(context.Background(), booking.ID.String())
	if err != nil || cancelled.Status != entity.BookingStatusCancelled {
		t.Fatalf("unexpected cancel result: %v %+v", err, cancelled)
	}
	_, err = service.CancelBooking(context.Background(), "bad")
	if KindOf(err) != KindValidation {
		t.Fatalf("expected validation, got %v", err)
	}
	_, err = service.CancelBooking(context.Background(), booking.ID.String())
	if KindOf(err) != KindValidation {
		t.Fatalf("expected repeated cancel validation, got %v", err)
	}

	active := validBooking()
	repo.bookings[active.ID] = active
	repo.updateBook = errors.New("db")
	_, err = service.CancelBooking(context.Background(), active.ID.String())
	if KindOf(err) != KindInternal {
		t.Fatalf("expected internal, got %v", err)
	}
}

func TestDeleteBooking(t *testing.T) {
	repo := newMemoryRepo()
	service := NewBookingService(repo, repo)
	booking := validBooking()
	repo.bookings[booking.ID] = booking

	if err := service.DeleteBooking(context.Background(), booking.ID.String()); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}
	if err := service.DeleteBooking(context.Background(), "bad"); KindOf(err) != KindValidation {
		t.Fatalf("expected validation, got %v", err)
	}
	repo.deleteBook = errors.New("missing")
	if err := service.DeleteBooking(context.Background(), booking.ID.String()); KindOf(err) != KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestClassroomFacade(t *testing.T) {
	now := fixedNow()
	repo := newMemoryRepo()
	facade := NewClassroomFacade(repo, repo, WithClock(func() time.Time { return now }))
	room, err := facade.CreateRoom(context.Background(), CreateRoomInput{Name: "Фасадная", Building: "Главный", Floor: 1, Capacity: 20})
	if err != nil {
		t.Fatalf("unexpected room error: %v", err)
	}
	if rooms, err := facade.ListRooms(context.Background()); err != nil || len(rooms) != 1 {
		t.Fatalf("unexpected rooms: %v %+v", err, rooms)
	}
	booking, err := facade.CreateBooking(context.Background(), validBookingInput(room.ID, now))
	if err != nil {
		t.Fatalf("unexpected booking error: %v", err)
	}
	if bookings, err := facade.ListBookings(context.Background()); err != nil || len(bookings) != 1 {
		t.Fatalf("unexpected bookings: %v %+v", err, bookings)
	}
	if got, err := facade.GetBooking(context.Background(), booking.ID.String()); err != nil || got.ID != booking.ID {
		t.Fatalf("unexpected get: %v %+v", err, got)
	}
	if cancelled, err := facade.CancelBooking(context.Background(), booking.ID.String()); err != nil || cancelled.Status != entity.BookingStatusCancelled {
		t.Fatalf("unexpected cancel: %v %+v", err, cancelled)
	}
	if err := facade.DeleteBooking(context.Background(), booking.ID.String()); err != nil {
		t.Fatalf("unexpected delete: %v", err)
	}
}

func TestPolicies(t *testing.T) {
	now := fixedNow()
	repo := newMemoryRepo()
	room := validRoom()
	draft := service.BookingDraft{
		Room:         room,
		Participants: 10,
		Slot: entity.TimeSlot{
			StartsAt: now.Add(2 * time.Hour),
			EndsAt:   now.Add(3 * time.Hour),
		},
	}

	if err := (WorkingHoursPolicy{StartHour: 8, EndHour: 22}).Validate(context.Background(), draft); err != nil {
		t.Fatalf("unexpected working hours error: %v", err)
	}
	early := draft
	early.Slot.StartsAt = time.Date(2026, 5, 16, 7, 0, 0, 0, time.UTC)
	early.Slot.EndsAt = time.Date(2026, 5, 16, 8, 0, 0, 0, time.UTC)
	if !errors.Is((WorkingHoursPolicy{StartHour: 8, EndHour: 22}).Validate(context.Background(), early), ErrOutsideWorkingHours) {
		t.Fatal("expected early error")
	}
	late := draft
	late.Slot.StartsAt = time.Date(2026, 5, 16, 21, 0, 0, 0, time.UTC)
	late.Slot.EndsAt = time.Date(2026, 5, 16, 22, 1, 0, 0, time.UTC)
	if !errors.Is((WorkingHoursPolicy{StartHour: 8, EndHour: 22}).Validate(context.Background(), late), ErrOutsideWorkingHours) {
		t.Fatal("expected late error")
	}

	if err := (CapacityPolicy{}).Validate(context.Background(), draft); err != nil {
		t.Fatalf("unexpected capacity error: %v", err)
	}
	draft.Participants = 500
	if !errors.Is((CapacityPolicy{}).Validate(context.Background(), draft), ErrCapacityExceeded) {
		t.Fatal("expected capacity error")
	}

	draft.Participants = 10
	if err := (ConflictPolicy{Bookings: repo}).Validate(context.Background(), draft); err != nil {
		t.Fatalf("unexpected conflict policy error: %v", err)
	}
	repo.overlap = true
	if !errors.Is((ConflictPolicy{Bookings: repo}).Validate(context.Background(), draft), ErrRoomBusy) {
		t.Fatal("expected busy error")
	}
	repo.overlap = false
	repo.overlapBook = errors.New("db")
	if err := (ConflictPolicy{Bookings: repo}).Validate(context.Background(), draft); err == nil {
		t.Fatal("expected repository error")
	}
	if len(DefaultPolicies(repo)) != 3 {
		t.Fatal("expected default policies")
	}
}

func fixedNow() time.Time {
	return time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
}

func validRoom() entity.Room {
	now := fixedNow()
	return entity.Room{
		BaseEntity: entity.BaseEntity{ID: uuid.New(), CreatedAt: now, UpdatedAt: now},
		Name:       "Лекционная",
		Building:   "Главный",
		Floor:      2,
		Capacity:   40,
	}
}

func validBooking() entity.Booking {
	now := fixedNow()
	user, _ := entity.NewUser("Иван", "ivan@example.com")
	return entity.Booking{
		BaseEntity:   entity.BaseEntity{ID: uuid.New(), CreatedAt: now, UpdatedAt: now},
		RoomID:       uuid.New(),
		Title:        "Семинар",
		Organizer:    user,
		Participants: 10,
		Slot: entity.TimeSlot{
			StartsAt: now.Add(2 * time.Hour),
			EndsAt:   now.Add(3 * time.Hour),
		},
		Status: entity.BookingStatusActive,
	}
}

func validBookingInput(roomID uuid.UUID, now time.Time) CreateBookingInput {
	id := roomID.String()
	if roomID == uuid.Nil {
		id = "bad"
	}
	return CreateBookingInput{
		RoomID:       id,
		Title:        "Семинар",
		Organizer:    "Иван",
		Email:        "ivan@example.com",
		Participants: 10,
		StartsAt:     now.Add(2 * time.Hour),
		EndsAt:       now.Add(3 * time.Hour),
	}
}

func withOrganizer(input CreateBookingInput, name string, email string) CreateBookingInput {
	input.Organizer = name
	input.Email = email
	return input
}

func withSlot(input CreateBookingInput, startsAt time.Time, endsAt time.Time) CreateBookingInput {
	input.StartsAt = startsAt
	input.EndsAt = endsAt
	return input
}

func withTitle(input CreateBookingInput, title string) CreateBookingInput {
	input.Title = title
	return input
}
