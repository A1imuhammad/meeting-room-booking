package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"meeting-room-booking/internal/config"
	"meeting-room-booking/internal/http/dto"
	"meeting-room-booking/internal/http/handlers"
	mw "meeting-room-booking/internal/middleware"
	"meeting-room-booking/internal/storage/postgres"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	roomServ "meeting-room-booking/internal/services/rooms"
	schedulesServ "meeting-room-booking/internal/services/schedules"

	slotServ "meeting-room-booking/internal/services/slots"
	slotRepo "meeting-room-booking/internal/storage/slot"

	roomrepo "meeting-room-booking/internal/storage/room"
	schedulerepo "meeting-room-booking/internal/storage/schedule"

	authServ "meeting-room-booking/internal/services/auth"
	bookingServ "meeting-room-booking/internal/services/booking"
	conferenceServ "meeting-room-booking/internal/services/conference"
	bookingrepo "meeting-room-booking/internal/storage/booking"
	userrepo "meeting-room-booking/internal/storage/user"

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

func main() {
	cfg := config.MustLoad()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := setupLogger(cfg.Env)
	log.Info("starting application", slog.String("env", cfg.Env))

	storage, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		panic(err)
	}
	defer storage.Pool.Close()

	roomRepo := roomrepo.NewRoomRepo(storage.Pool)
	roomService := roomServ.NewRoomService(roomRepo, log)

	scheduleRepo := schedulerepo.NewScheduleRepo(storage.Pool)
	scheduleService := schedulesServ.NewScheduleService(scheduleRepo, roomRepo, log)

	slotRepo := slotRepo.NewSlotRepo(storage.Pool)
	slotService := slotServ.NewSlotService(slotRepo, scheduleRepo, roomRepo, log)

	bookingRepo := bookingrepo.NewBookingRepo(storage.Pool)
	conferenceService := conferenceServ.NewMockService()
	bookingService := bookingServ.NewBookingService(bookingRepo, slotRepo, conferenceService, log)
	userRepo := userrepo.NewUserRepo(storage.Pool)
	authService := authServ.NewAuthService(userRepo, log, cfg.JWT.Secret, cfg.JWT.TTL)

	router := chi.NewRouter()
	router.Use(mw.TrimPathSpaces())
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Post("/register", handlers.Register(authService))
	router.Post("/login", handlers.Login(authService))
	router.Post("/dummyLogin", mw.DummyLogin(cfg.JWT.Secret, cfg.JWT.TTL, storage.Pool))
	router.Get("/_info", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dto.StatusResponse{Status: "ok"})
	})

	router.Group(func(r chi.Router) {
		r.Use(mw.JWTAuth(cfg.JWT.Secret))

		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(dto.StatusResponse{Status: "authorized"})
		})

		r.With(mw.RequireRole("admin")).Post("/rooms/create", handlers.CreateRoom(roomService))
		r.With(mw.RequireRole("admin")).Post("/rooms/{roomId}/schedule/create", handlers.CreateSchedule(scheduleService))
		r.With(mw.RequireRole("admin")).Get("/bookings/list", handlers.ListBookings(bookingService))

		r.With(mw.RequireRole("user")).Post("/bookings/create", handlers.CreateBooking(bookingService))
		r.With(mw.RequireRole("user")).Get("/bookings/my", handlers.MyBookings(bookingService))
		r.With(mw.RequireRole("user")).Post("/bookings/{bookingId}/cancel", handlers.CancelBooking(bookingService))

		r.Get("/rooms/list", handlers.ListRooms(roomService))
		r.Get("/rooms/{roomId}/slots/list", handlers.ListSlots(slotService))
		r.Post("/rooms/list", handlers.ListRooms(roomService))
	})

	server := &http.Server{
		Addr:         cfg.HttpServer.Address,
		Handler:      router,
		ReadTimeout:  cfg.HttpServer.Timeout,
		WriteTimeout: cfg.HttpServer.Timeout,
		IdleTimeout:  cfg.HttpServer.IdleTimeout,
	}

	serverErrCh := make(chan error, 1)
	go func() {
		log.Info("http server started", slog.String("address", cfg.HttpServer.Address))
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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HttpServer.Timeout)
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

	log := slog.New(handler)

	return log
}
