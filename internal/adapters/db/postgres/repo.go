package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/domain/service"
)

var ErrNotFound = errors.New("record not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRoom(ctx context.Context, room entity.Room) error {
	equipment, err := equipmentToJSON(room.Equipment)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO rooms (id, name, building, floor, capacity, equipment, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, room.ID, room.Name, room.Building, room.Floor, room.Capacity, equipment, room.CreatedAt, room.UpdatedAt)
	if isUniqueViolation(err) {
		return service.ErrDuplicateRoom
	}
	return err
}

func (r *Repository) GetRoom(ctx context.Context, id uuid.UUID) (entity.Room, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, building, floor, capacity, equipment, created_at, updated_at
		FROM rooms
		WHERE id = $1
	`, id)
	return scanRoom(row)
}

func (r *Repository) ListRooms(ctx context.Context) ([]entity.Room, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, building, floor, capacity, equipment, created_at, updated_at
		FROM rooms
		ORDER BY building, floor, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rooms := make([]entity.Room, 0)
	for rows.Next() {
		room, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *Repository) RoomExists(ctx context.Context, name string, building string, floor int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM rooms
			WHERE lower(name) = lower($1)
			  AND lower(building) = lower($2)
			  AND floor = $3
		)
	`, name, building, floor).Scan(&exists)
	return exists, err
}

func (r *Repository) CreateBooking(ctx context.Context, booking entity.Booking) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO bookings (
			id, room_id, title, organizer_name, organizer_email, participants,
			starts_at, ends_at, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, booking.ID, booking.RoomID, booking.Title, booking.Organizer.Name, booking.Organizer.Email,
		booking.Participants, booking.Slot.StartsAt, booking.Slot.EndsAt, booking.Status, booking.CreatedAt, booking.UpdatedAt)
	return err
}

func (r *Repository) GetBooking(ctx context.Context, id uuid.UUID) (entity.Booking, error) {
	row := r.db.QueryRowContext(ctx, bookingSelect()+` WHERE id = $1`, id)
	return scanBooking(row)
}

func (r *Repository) ListBookings(ctx context.Context) ([]entity.Booking, error) {
	rows, err := r.db.QueryContext(ctx, bookingSelect()+` ORDER BY starts_at, title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]entity.Booking, 0)
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *Repository) UpdateBooking(ctx context.Context, booking entity.Booking) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE bookings
		SET title = $2,
		    organizer_name = $3,
		    organizer_email = $4,
		    participants = $5,
		    starts_at = $6,
		    ends_at = $7,
		    status = $8,
		    updated_at = $9
		WHERE id = $1
	`, booking.ID, booking.Title, booking.Organizer.Name, booking.Organizer.Email,
		booking.Participants, booking.Slot.StartsAt, booking.Slot.EndsAt, booking.Status, booking.UpdatedAt)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteBooking(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM bookings WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) HasActiveOverlap(ctx context.Context, roomID uuid.UUID, startsAt time.Time, endsAt time.Time) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM bookings
			WHERE room_id = $1
			  AND status = 'active'
			  AND starts_at < $3
			  AND ends_at > $2
		)
	`, roomID, startsAt, endsAt).Scan(&exists)
	return exists, err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRoom(row scanner) (entity.Room, error) {
	var room entity.Room
	var raw []byte
	err := row.Scan(&room.ID, &room.Name, &room.Building, &room.Floor, &room.Capacity, &raw, &room.CreatedAt, &room.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Room{}, ErrNotFound
	}
	if err != nil {
		return entity.Room{}, err
	}
	room.Equipment, err = equipmentFromJSON(raw)
	if err != nil {
		return entity.Room{}, err
	}
	return room, nil
}

func scanBooking(row scanner) (entity.Booking, error) {
	var booking entity.Booking
	err := row.Scan(
		&booking.ID,
		&booking.RoomID,
		&booking.Title,
		&booking.Organizer.Name,
		&booking.Organizer.Email,
		&booking.Participants,
		&booking.Slot.StartsAt,
		&booking.Slot.EndsAt,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Booking{}, ErrNotFound
	}
	if err != nil {
		return entity.Booking{}, err
	}
	return booking, nil
}

func equipmentToJSON(items []entity.Equipment) ([]byte, error) {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return json.Marshal(names)
}

func equipmentFromJSON(raw []byte) ([]entity.Equipment, error) {
	var names []string
	if len(raw) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(raw, &names); err != nil {
		return nil, err
	}
	items := make([]entity.Equipment, 0, len(names))
	for _, name := range names {
		items = append(items, entity.Equipment{Name: name})
	}
	return items, nil
}

func bookingSelect() string {
	return `
		SELECT id, room_id, title, organizer_name, organizer_email,
		       participants, starts_at, ends_at, status, created_at, updated_at
		FROM bookings
	`
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
