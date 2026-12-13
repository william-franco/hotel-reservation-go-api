package app

import (
	"net/http"

	"github.com/william-franco/hotel-reservation-go-api/internal/application"
	infraauth "github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/auth"
	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/database"
	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/external/viacep"
	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/http/handler"
	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/http/router"
	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/persistence"
	"github.com/william-franco/hotel-reservation-go-api/internal/ports"
)

// BuildRouter wires dependencies and returns the HTTP handler.
func BuildRouter(db *database.DB) http.Handler {
	return BuildRouterWithCEP(db, viacep.NewAdapter())
}

// BuildRouterWithCEP allows injecting a CEP lookup adapter (tests).
func BuildRouterWithCEP(db *database.DB, cep ports.AddressLookup) http.Handler {
	authRepo := persistence.NewAuthRepository(db)
	roomsRepo := persistence.NewRoomsRepository(db)
	reservationsRepo := persistence.NewReservationsRepository(db)
	tokens := infraauth.NewJWTIssuer()

	adminAuth := application.NewAdminAuthService(authRepo, tokens)
	clientAuth := application.NewClientAuthService(authRepo, authRepo, cep, tokens)
	roomsSvc := application.NewRoomsService(roomsRepo)
	resSvc := application.NewReservationsService(reservationsRepo, roomsRepo)
	clientsSvc := application.NewClientsService(authRepo)
	addressSvc := application.NewAddressService(cep)

	return router.New(router.Handlers{
		Health:       &handler.HealthHandler{},
		AdminAuth:    handler.NewAdminAuthHandler(adminAuth),
		ClientAuth:   handler.NewClientAuthHandler(clientAuth),
		Address:      handler.NewAddressHandler(addressSvc),
		Rooms:        handler.NewRoomsHandler(roomsSvc),
		Reservations: handler.NewReservationsHandler(resSvc),
		Clients:      handler.NewClientsHandler(clientsSvc, resSvc),
	})
}