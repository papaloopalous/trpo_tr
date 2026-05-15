package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/papaloopalous/trpo/internal/controller/http/dto"
	"github.com/papaloopalous/trpo/internal/domain/entity"
	"github.com/papaloopalous/trpo/internal/usecase"
)

type bookingUsecase interface {
	CreateRoom(ctx context.Context, input usecase.CreateRoomInput) (entity.Room, error)
	ListRooms(ctx context.Context) ([]entity.Room, error)
	CreateBooking(ctx context.Context, input usecase.CreateBookingInput) (entity.Booking, error)
	ListBookings(ctx context.Context) ([]entity.Booking, error)
	GetBooking(ctx context.Context, id string) (entity.Booking, error)
	CancelBooking(ctx context.Context, id string) (entity.Booking, error)
	DeleteBooking(ctx context.Context, id string) error
}

type Handler struct {
	service bookingUsecase
}

func NewHandler(service bookingUsecase) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	room, err := h.service.CreateRoom(r.Context(), usecase.CreateRoomInput{
		Name:      request.Name,
		Building:  request.Building,
		Floor:     request.Floor,
		Capacity:  request.Capacity,
		Equipment: request.Equipment,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, roomToResponse(room))
}

func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.service.ListRooms(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}
	response := make([]dto.RoomResponse, 0, len(rooms))
	for _, room := range rooms {
		response = append(response, roomToResponse(room))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	booking, err := h.service.CreateBooking(r.Context(), usecase.CreateBookingInput{
		RoomID:       request.RoomID,
		Title:        request.Title,
		Organizer:    request.Organizer,
		Email:        request.Email,
		Participants: request.Participants,
		StartsAt:     request.StartsAt,
		EndsAt:       request.EndsAt,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, bookingToResponse(booking))
}

func (h *Handler) ListBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := h.service.ListBookings(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}
	response := make([]dto.BookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		response = append(response, bookingToResponse(booking))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) GetBooking(w http.ResponseWriter, r *http.Request) {
	booking, err := h.service.GetBooking(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bookingToResponse(booking))
}

func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	booking, err := h.service.CancelBooking(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bookingToResponse(booking))
}

func (h *Handler) DeleteBooking(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteBooking(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeAppError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func roomToResponse(room entity.Room) dto.RoomResponse {
	equipment := make([]string, 0, len(room.Equipment))
	for _, item := range room.Equipment {
		equipment = append(equipment, item.Name)
	}
	return dto.RoomResponse{
		ID:        room.ID.String(),
		Name:      room.Name,
		Building:  room.Building,
		Floor:     room.Floor,
		Capacity:  room.Capacity,
		Equipment: equipment,
		CreatedAt: room.CreatedAt,
		UpdatedAt: room.UpdatedAt,
	}
}

func bookingToResponse(booking entity.Booking) dto.BookingResponse {
	return dto.BookingResponse{
		ID:           booking.ID.String(),
		RoomID:       booking.RoomID.String(),
		Title:        booking.Title,
		Organizer:    booking.Organizer.Name,
		Email:        booking.Organizer.Email,
		Participants: booking.Participants,
		StartsAt:     booking.Slot.StartsAt,
		EndsAt:       booking.Slot.EndsAt,
		Status:       string(booking.Status),
		CreatedAt:    booking.CreatedAt,
		UpdatedAt:    booking.UpdatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeAppError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch usecase.KindOf(err) {
	case usecase.KindValidation:
		status = http.StatusBadRequest
	case usecase.KindNotFound:
		status = http.StatusNotFound
	case usecase.KindConflict:
		status = http.StatusConflict
	case usecase.KindInternal:
		status = http.StatusInternalServerError
	}
	message := err.Error()
	var appErr *usecase.AppError
	if errors.As(err, &appErr) && appErr.Kind == usecase.KindInternal {
		message = "internal error"
	}
	writeError(w, status, message)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}
