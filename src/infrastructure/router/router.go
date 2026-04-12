package router

import (
	"app/src/infrastructure/repository"
	"app/src/presentation"
	"app/src/usecase"
	"database/sql"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(db *sql.DB) *chi.Mux {
	// Repositories
	userRepo := repository.NewUserRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	reservationRepo := repository.NewReservationRepository(db)

	// Use cases
	listRoomsUC := usecase.NewListRoomsInteractor(roomRepo)
	getRoomUC := usecase.NewGetRoomInteractor(roomRepo)
	createReservationUC := usecase.NewCreateReservationInteractor(reservationRepo, roomRepo, userRepo)
	listReservationsUC := usecase.NewListReservationsInteractor(reservationRepo)
	cancelReservationUC := usecase.NewCancelReservationInteractor(reservationRepo)

	// Handlers
	listRoomsHandler := presentation.NewListRoomsHandler(listRoomsUC)
	getRoomHandler := presentation.NewGetRoomHandler(getRoomUC)
	createReservationHandler := presentation.NewCreateReservationHandler(createReservationUC)
	listReservationsHandler := presentation.NewListReservationsHandler(listReservationsUC)
	cancelReservationHandler := presentation.NewCancelReservationHandler(cancelReservationUC)

	// Router
	mux := chi.NewRouter()
	mux.Use(middleware.Logger)
	mux.Use(middleware.Recoverer)

	mux.Get("/rooms", listRoomsHandler.ServeHTTP)
	mux.Get("/rooms/{id}", getRoomHandler.ServeHTTP)
	mux.Get("/reservations", listReservationsHandler.ServeHTTP)
	mux.Post("/reservations", createReservationHandler.ServeHTTP)
	mux.Delete("/reservations/{id}", cancelReservationHandler.ServeHTTP)

	return mux
}
