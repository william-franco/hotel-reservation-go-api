package ports

import (
	"context"

	"github.com/william-franco/hotel-reservation-go-api/internal/domain"
)

// RoomRepository persists rooms.
type RoomRepository interface {
	CreateRoom(ctx context.Context, room *domain.Room) (*domain.Room, error)
	UpdateRoom(ctx context.Context, room *domain.Room) (*domain.Room, error)
	DeleteRoom(ctx context.Context, id int64) error
	ListRooms(ctx context.Context, limit, offset int) ([]domain.Room, error)
	RoomByID(ctx context.Context, id int64) (*domain.Room, error)
}
