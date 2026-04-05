package e2e

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	bookingsvc "meeting-room-booking/internal/services/booking"
	roomsvc "meeting-room-booking/internal/services/rooms"
	schedulesvc "meeting-room-booking/internal/services/schedules"
	slotsvc "meeting-room-booking/internal/services/slots"
	"slices"
	"testing"
	"time"
)

type inMemoryStore struct {
	rooms      map[string]models.Room
	schedules  map[string]models.Schedule
	slots      map[string]models.Slot
	bookings   map[string]models.Booking
	createdSeq int
}

func newStore() *inMemoryStore {
	return &inMemoryStore{
		rooms:     make(map[string]models.Room),
		schedules: make(map[string]models.Schedule),
		slots:     make(map[string]models.Slot),
		bookings:  make(map[string]models.Booking),
	}
}

func (s *inMemoryStore) CreateRoom(ctx context.Context, room models.Room) (models.Room, error) {
	room.CreatedAt = time.Now().UTC()
	s.rooms[room.ID] = room
	return room, nil
}

func (s *inMemoryStore) ListRooms(ctx context.Context) ([]models.Room, error) {
	res := make([]models.Room, 0, len(s.rooms))
	for _, room := range s.rooms {
		res = append(res, room)
	}
	return res, nil
}

func (s *inMemoryStore) RoomExists(ctx context.Context, roomID string) (bool, error) {
	_, ok := s.rooms[roomID]
	return ok, nil
}

func (s *inMemoryStore) CreateSchedule(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
	if _, exists := s.schedules[schedule.RoomID]; exists {
		return models.Schedule{}, errors.New("schedule exists")
	}
	s.schedules[schedule.RoomID] = schedule
	return schedule, nil
}

func (s *inMemoryStore) GetByRoomID(ctx context.Context, roomID string) (*models.Schedule, error) {
	schedule, ok := s.schedules[roomID]
	if !ok {
		return nil, nil
	}
	return &schedule, nil
}

func (s *inMemoryStore) CreateBatch(ctx context.Context, slots []models.Slot) error {
	for _, slot := range slots {
		if _, exists := s.slots[slot.ID]; exists {
			continue
		}
		s.slots[slot.ID] = slot
	}
	return nil
}

func (s *inMemoryStore) GetSlotsByDate(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)
	var res []models.Slot
	for _, slot := range s.slots {
		if slot.RoomID != roomID {
			continue
		}
		if (slot.StartTime.Equal(dayStart) || slot.StartTime.After(dayStart)) && slot.StartTime.Before(dayEnd) {
			res = append(res, slot)
		}
	}
	slices.SortFunc(res, func(a, b models.Slot) int {
		if a.StartTime.Before(b.StartTime) {
			return -1
		}
		if a.StartTime.After(b.StartTime) {
			return 1
		}
		return 0
	})
	return res, nil
}

func (s *inMemoryStore) GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	slots, _ := s.GetSlotsByDate(ctx, roomID, date)
	var res []models.Slot
	for _, slot := range slots {
		isBooked := false
		for _, booking := range s.bookings {
			if booking.SlotID == slot.ID && booking.Status == "active" {
				isBooked = true
				break
			}
		}
		if !isBooked {
			res = append(res, slot)
		}
	}
	return res, nil
}

func (s *inMemoryStore) GetByID(ctx context.Context, slotID string) (models.Slot, error) {
	slot, ok := s.slots[slotID]
	if !ok {
		return models.Slot{}, errors.New("slot not found")
	}
	return slot, nil
}

func (s *inMemoryStore) Create(ctx context.Context, booking models.Booking) (models.Booking, error) {
	for _, existing := range s.bookings {
		if existing.SlotID == booking.SlotID && existing.Status == "active" {
			return models.Booking{}, errors.New("slot already booked")
		}
	}
	booking.CreatedAt = time.Now().UTC()
	s.bookings[booking.ID] = booking
	return booking, nil
}

func (s *inMemoryStore) IsSlotAvailable(ctx context.Context, slotID string) (bool, error) {
	for _, booking := range s.bookings {
		if booking.SlotID == slotID && booking.Status == "active" {
			return false, nil
		}
	}
	return true, nil
}

func (s *inMemoryStore) Cancel(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
	booking, ok := s.bookings[bookingID]
	if !ok {
		return models.Booking{}, errors.New("booking not found")
	}
	if booking.UserID != userID {
		return models.Booking{}, errors.New("forbidden booking cancel")
	}
	booking.Status = "cancelled"
	s.bookings[booking.ID] = booking
	return booking, nil
}

func (s *inMemoryStore) GetMy(ctx context.Context, userID string) ([]models.Booking, error) {
	var res []models.Booking
	for _, booking := range s.bookings {
		if booking.UserID == userID {
			res = append(res, booking)
		}
	}
	return res, nil
}

func (s *inMemoryStore) List(ctx context.Context, limit, offset int) ([]models.Booking, int, error) {
	var items []models.Booking
	for _, booking := range s.bookings {
		items = append(items, booking)
	}
	return items, len(items), nil
}

func TestE2E_CreateRoomScheduleBooking(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := newStore()

	roomService := roomsvc.NewRoomService(store, log)
	scheduleService := schedulesvc.NewScheduleService(store, store, log)
	slotService := slotsvc.NewSlotService(store, store, store, log)
	bookingService := bookingsvc.NewBookingService(store, store, nil, log)

	room, err := roomService.CreateRoom(ctx, "Board room", nil, intPtr(8))
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	date := time.Now().UTC().Add(24 * time.Hour)
	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	_, err = scheduleService.CreateSchedule(ctx, room.ID, []int{weekday}, clock("09:00"), clock("10:00"))
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	slots, err := slotService.GetAvailableSlots(ctx, room.ID, date)
	if err != nil {
		t.Fatalf("get slots: %v", err)
	}
	if len(slots) == 0 {
		t.Fatalf("expected generated slots")
	}

	booking, err := bookingService.Create(ctx, "user-1", slots[0].ID, false)
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}
	if booking.Status != "active" {
		t.Fatalf("expected active booking")
	}
}

func TestE2E_CancelBookingMakesSlotAvailable(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := newStore()

	roomService := roomsvc.NewRoomService(store, log)
	scheduleService := schedulesvc.NewScheduleService(store, store, log)
	slotService := slotsvc.NewSlotService(store, store, store, log)
	bookingService := bookingsvc.NewBookingService(store, store, nil, log)

	room, _ := roomService.CreateRoom(ctx, "Small room", nil, intPtr(4))
	date := time.Now().UTC().Add(24 * time.Hour)
	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	_, _ = scheduleService.CreateSchedule(ctx, room.ID, []int{weekday}, clock("11:00"), clock("12:00"))

	availableBefore, _ := slotService.GetAvailableSlots(ctx, room.ID, date)
	booking, _ := bookingService.Create(ctx, "user-1", availableBefore[0].ID, false)
	availableAfterBooking, _ := slotService.GetAvailableSlots(ctx, room.ID, date)
	if len(availableAfterBooking) >= len(availableBefore) {
		t.Fatalf("expected one less available slot after booking")
	}

	_, err := bookingService.Cancel(ctx, booking.ID, "user-1")
	if err != nil {
		t.Fatalf("cancel booking: %v", err)
	}

	availableAfterCancel, _ := slotService.GetAvailableSlots(ctx, room.ID, date)
	if len(availableAfterCancel) != len(availableBefore) {
		t.Fatalf("expected slot to become available again after cancel")
	}
}

func intPtr(v int) *int { return &v }

func clock(v string) time.Time {
	t, _ := time.Parse("15:04", v)
	return t
}
