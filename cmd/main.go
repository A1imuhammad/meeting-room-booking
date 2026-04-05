package main

import (
	"context"
	"errors"
	"log/slog"
	"meeting-room-booking/internal/config"
	"meeting-room-booking/internal/http/handlers"
	mw "meeting-room-booking/internal/middleware"
	authServ "meeting-room-booking/internal/services/auth"
	bookingServ "meeting-room-booking/internal/services/booking"
	conferenceServ "meeting-room-booking/internal/services/conference"
	roomServ "meeting-room-booking/internal/services/rooms"
	schedulesServ "meeting-room-booking/internal/services/schedules"
	slotServ "meeting-room-booking/internal/services/slots"
	bookingrepo "meeting-room-booking/internal/storage/booking"
	"meeting-room-booking/internal/storage/postgres"
	roomrepo "meeting-room-booking/internal/storage/room"
	schedulerepo "meeting-room-booking/internal/storage/schedule"
	slotRepo "meeting-room-booking/internal/storage/slot"
	userrepo "meeting-room-booking/internal/storage/user"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	slogzap "github.com/samber/slog-zap"
	"go.uber.org/zap"
)

const (
	EnvLocal = "local"
	EnvDev   = "dev"
	EnvProd  = "prod"
)

type appServices struct {
	auth     *authServ.AuthService
	room     *roomServ.RoomService
	schedule *schedulesServ.ScheduleService
	slot     *slotServ.SlotService
	booking  *bookingServ.BookingService
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg := config.MustLoad()
	log := setupLogger(cfg.Env)
	log.Info("starting application", slog.String("env", cfg.Env))

	storage, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		panic(err)
	}
	defer storage.Pool.Close()

	services := buildServices(storage, cfg, log)
	router := buildRouter(services, cfg, storage)
	server := newHTTPServer(cfg, router)

	runServer(ctx, log, server)
}

func buildServices(storage *postgres.Storage, cfg *config.Config, log *slog.Logger) appServices {
	roomRepo := roomrepo.NewRoomRepo(storage.Pool)
	scheduleRepo := schedulerepo.NewScheduleRepo(storage.Pool)
	slotStorage := slotRepo.NewSlotRepo(storage.Pool)
	bookingRepo := bookingrepo.NewBookingRepo(storage.Pool)
	userRepo := userrepo.NewUserRepo(storage.Pool)

	return appServices{
		auth:     authServ.NewAuthService(userRepo, log, cfg.JWT.Secret, cfg.JWT.TTL),
		room:     roomServ.NewRoomService(roomRepo, log),
		schedule: schedulesServ.NewScheduleService(scheduleRepo, roomRepo, log),
		slot:     slotServ.NewSlotService(slotStorage, scheduleRepo, roomRepo, log),
		booking:  bookingServ.NewBookingService(bookingRepo, slotStorage, conferenceServ.NewMockService(), log),
	}
}

func buildRouter(services appServices, cfg *config.Config, storage *postgres.Storage) http.Handler {
	router := chi.NewRouter()
	router.Use(mw.TrimPathSpaces())
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Post("/register", handlers.Register(services.auth))
	router.Post("/login", handlers.Login(services.auth))
	router.Post("/dummyLogin", mw.DummyLogin(cfg.JWT.Secret, cfg.JWT.TTL, storage.Pool))
	router.Get("/_info", handlers.Info())

	router.Group(func(r chi.Router) {
		r.Use(mw.JWTAuth(cfg.JWT.Secret))

		r.Get("/me", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"authorized"}`))
		})

		r.With(mw.RequireRole("admin")).Post("/rooms/create", handlers.CreateRoom(services.room))
		r.With(mw.RequireRole("admin")).Post("/rooms/{roomId}/schedule/create", handlers.CreateSchedule(services.schedule))
		r.With(mw.RequireRole("admin")).Get("/bookings/list", handlers.ListBookings(services.booking))

		r.With(mw.RequireRole("user")).Post("/bookings/create", handlers.CreateBooking(services.booking))
		r.With(mw.RequireRole("user")).Get("/bookings/my", handlers.MyBookings(services.booking))
		r.With(mw.RequireRole("user")).Post("/bookings/{bookingId}/cancel", handlers.CancelBooking(services.booking))

		r.Get("/rooms/list", handlers.ListRooms(services.room))
		r.Get("/rooms/{roomId}/slots/list", handlers.ListSlots(services.slot))
		r.Post("/rooms/list", handlers.ListRooms(services.room))
	})

	return router
}

func newHTTPServer(cfg *config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         cfg.HttpServer.Address,
		Handler:      handler,
		ReadTimeout:  cfg.HttpServer.Timeout,
		WriteTimeout: cfg.HttpServer.Timeout,
		IdleTimeout:  cfg.HttpServer.IdleTimeout,
	}
}

func runServer(ctx context.Context, log *slog.Logger, server *http.Server) {
	serverErrCh := make(chan error, 1)
	go func() {
		log.Info("http server started", slog.String("address", server.Addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
			return
		}
		serverErrCh <- nil
	}()

	select {
	case err := <-serverErrCh:
		if err != nil {
			log.Error("http server stopped with error", slog.String("error", err.Error()))
			panic(err)
		}
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), server.ReadTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("failed to gracefully shutdown server", slog.String("error", err.Error()))
		if closeErr := server.Close(); closeErr != nil {
			log.Error("failed to force close server", slog.String("error", closeErr.Error()))
		}
	}

	log.Info("http server stopped")
}

func setupLogger(env string) *slog.Logger {
	var zapLogger *zap.Logger
	var err error

	switch env {
	case EnvLocal:
		zapLogger, err = zap.NewDevelopment()
	case EnvDev:
		zapLogger, err = zap.NewDevelopment()
	case EnvProd:
		zapLogger, err = zap.NewProduction()
	default:
		zapLogger, err = zap.NewProduction()
	}

	if err != nil {
		panic(err)
	}

	handler := slogzap.Option{
		Logger: zapLogger,
		Level:  slog.LevelDebug,
	}.NewZapHandler()

	return slog.New(handler)
}
