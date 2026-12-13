package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/config"
	"github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/http/handler"
	appmiddleware "github.com/william-franco/hotel-reservation-go-api/internal/infrastructure/http/middleware"

	_ "github.com/william-franco/hotel-reservation-go-api/docs"
)

// Handlers groups HTTP handlers for routing.
type Handlers struct {
	Health        *handler.HealthHandler
	AdminAuth     *handler.AdminAuthHandler
	ClientAuth    *handler.ClientAuthHandler
	Address       *handler.AddressHandler
	Rooms         *handler.RoomsHandler
	Reservations  *handler.ReservationsHandler
	Clients       *handler.ClientsHandler
}

// New builds the HTTP router from pre-wired handlers.
func New(h Handlers) http.Handler {
	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", h.Health.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/admin/login", h.AdminAuth.Login)
		r.Post("/auth/client/register", h.ClientAuth.Register)
		r.Post("/auth/client/login", h.ClientAuth.Login)
		r.Get("/address/cep/{cep}", h.Address.GetByCEP)

		r.Get("/rooms", h.Rooms.List)
		r.Get("/rooms/{id}", h.Rooms.GetByID)
		r.Get("/reservations/{id}", h.Reservations.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireAdmin())
			r.Post("/rooms", h.Rooms.Create)
			r.Put("/rooms/{id}", h.Rooms.Update)
			r.Delete("/rooms/{id}", h.Rooms.Delete)
		})

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireClient())
			r.Post("/reservations", h.Reservations.Create)
			r.Get("/clients/me", h.Clients.Me)
			r.Get("/clients/me/reservations", h.Clients.MyReservations)
		})
	})

	return r
}