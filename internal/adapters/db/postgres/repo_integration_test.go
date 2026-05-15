//go:build integration

package postgres

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/domain/service"
	clientpostgres "github.com/papaloopalous/trpo/pkg/client/postgres"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	dsn := startPostgres(t, ctx)
	db, err := clientpostgres.New(ctx, dsn)
	if err != nil {
		t.Fatalf("database error: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := clientpostgres.RunMigrations(ctx, db, migrationsDir(t)); err != nil {
		t.Fatalf("migration error: %v", err)
	}

	repo := NewRepository(db)
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	room, err := entity.NewRoom("Лекционная "+uuid.NewString(), "Главный", 2, 40, []string{"доска"}, now)
	if err != nil {
		t.Fatalf("room error: %v", err)
	}
	if err := repo.CreateRoom(ctx, *room); err != nil {
		t.Fatalf("create room error: %v", err)
	}
	exists, err := repo.RoomExists(ctx, room.Name, room.Building, room.Floor)
	if err != nil || !exists {
		t.Fatalf("room exists error: %v %v", err, exists)
	}
	duplicate := *room
	duplicate.ID = uuid.New()
	if err := repo.CreateRoom(ctx, duplicate); !errors.Is(err, service.ErrDuplicateRoom) {
		t.Fatalf("expected duplicate room error, got %v", err)
	}
	gotRoom, err := repo.GetRoom(ctx, room.ID)
	if err != nil || gotRoom.Name != room.Name {
		t.Fatalf("get room error: %v %+v", err, gotRoom)
	}
	rooms, err := repo.ListRooms(ctx)
	if err != nil || len(rooms) == 0 {
		t.Fatalf("list rooms error: %v %+v", err, rooms)
	}

	user, _ := entity.NewUser("Иван", "ivan@example.com")
	slot, _ := entity.NewTimeSlot(now.Add(time.Hour), now.Add(2*time.Hour), now)
	booking, err := entity.NewBooking(room.ID, "Семинар", user, 10, slot, now)
	if err != nil {
		t.Fatalf("booking error: %v", err)
	}
	if err := repo.CreateBooking(ctx, *booking); err != nil {
		t.Fatalf("create booking error: %v", err)
	}
	overlap, err := repo.HasActiveOverlap(ctx, room.ID, now.Add(90*time.Minute), now.Add(3*time.Hour))
	if err != nil || !overlap {
		t.Fatalf("overlap error: %v %v", err, overlap)
	}
	gotBooking, err := repo.GetBooking(ctx, booking.ID)
	if err != nil || gotBooking.Title != booking.Title {
		t.Fatalf("get booking error: %v %+v", err, gotBooking)
	}
	bookings, err := repo.ListBookings(ctx)
	if err != nil || len(bookings) == 0 {
		t.Fatalf("list bookings error: %v %+v", err, bookings)
	}
	if err := gotBooking.Cancel(now.Add(time.Minute)); err != nil {
		t.Fatalf("cancel error: %v", err)
	}
	if err := repo.UpdateBooking(ctx, gotBooking); err != nil {
		t.Fatalf("update booking error: %v", err)
	}
	if err := repo.DeleteBooking(ctx, gotBooking.ID); err != nil {
		t.Fatalf("delete booking error: %v", err)
	}
}

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller not found")
	}
	return filepath.Join(filepath.Dir(file), "../../../..", "migrations")
}

func startPostgres(t *testing.T, ctx context.Context) string {
	t.Helper()
	container, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("classrooms"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		if dockerUnavailable(err) {
			t.Skipf("docker is unavailable: %v", err)
		}
		t.Fatalf("postgres container error: %v", err)
	}
	t.Cleanup(func() {
		_ = container.Terminate(ctx)
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string error: %v", err)
	}
	return dsn
}

func dockerUnavailable(err error) bool {
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "permission denied") ||
		strings.Contains(text, "cannot connect") ||
		strings.Contains(text, "failed to create docker provider") ||
		strings.Contains(text, "docker daemon") ||
		strings.Contains(text, "no such file or directory")
}
