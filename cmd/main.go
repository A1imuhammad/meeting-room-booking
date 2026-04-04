package main

import (
	"context"
	"errors"
	"log/slog"
	"meeting-room-booking/internal/config"
	"meeting-room-booking/internal/http/handlers"
	mw "meeting-room-booking/internal/middleware"

	roomServ "meeting-room-booking/internal/services/rooms"
	schedulesServ "meeting-room-booking/internal/services/schedules"

	slotServ "meeting-room-booking/internal/services/slots"

	"meeting-room-booking/internal/storage/postgres"
	roomrepo "meeting-room-booking/internal/storage/room"
	schedulerepo "meeting-room-booking/internal/storage/schedule"

	slotRepo "meeting-room-booking/internal/storage/slot"
	"net/http"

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

	log := setupLogger(cfg.Env)
	log.Info("starting application", slog.String("env", cfg.Env))

	storage, err := postgres.New(context.Background(), cfg.Postgres)
	if err != nil {
		panic(err)
	}
	_ = storage

	roomRepo := roomrepo.NewRoomRepo(storage.Pool)
	roomService := roomServ.NewRoomService(roomRepo, log)

	slotRepo := slotRepo.NewSlotRepo(storage.Pool)
	slotService := slotServ.NewSlotService(slotRepo, log)

	scheduleRepo := schedulerepo.NewScheduleRepo(storage.Pool)
	scheduleService := schedulesServ.NewScheduleService(slotService, scheduleRepo, roomRepo, log)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)
	router.Post("/dummyLogin", mw.DummyLogin(cfg.JWT.Secret, cfg.JWT.TTL))

	router.Group(func(r chi.Router) {
		r.Use(mw.JWTAuth(cfg.JWT.Secret))

		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"authorized"}`))
		})

		r.With(mw.RequireRole("admin")).Post("/rooms/create", handlers.CreateRoom(roomService))
		r.With(mw.RequireRole("admin")).Post("/rooms/{roomId}/schedule/create", handlers.CreateSchedule(scheduleService))

		r.Get("/rooms/list", handlers.ListRooms(roomService))
		r.Post("/rooms/list", handlers.ListRooms(roomService))
	})

	server := &http.Server{
		Addr:         cfg.HttpServer.Address,
		Handler:      router,
		ReadTimeout:  cfg.HttpServer.Timeout,
		WriteTimeout: cfg.HttpServer.Timeout,
		IdleTimeout:  cfg.HttpServer.IdleTimeout,
	}

	log.Info("http server started", slog.String("address", cfg.HttpServer.Address))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("http server stopped with error", slog.String("error", err.Error()))
		panic(err)
	}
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
