package ports

import (
	"context"

	"github.com/william-franco/hotel-reservation-go-api/internal/domain"
)

// ReservationRepository persists reservations.
type ReservationRepository interface {
	HasReservationOverlap(ctx context.Context, roomID int64, checkIn, checkOut string) (bool, error)
	CreateReservation(ctx context.Context, res *domain.Reservation) (*domain.Reservation, error)
	ReservationByID(ctx context.Context, id int64) (*domain.Reservation, error)
	ListReservationsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Reservation, error)
}
