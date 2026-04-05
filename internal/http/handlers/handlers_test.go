package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/middleware"
	authservice "meeting-room-booking/internal/services/auth"
	bookingservice "meeting-room-booking/internal/services/booking"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type authServiceMock struct {
	registerFn func(ctx context.Context, email, password, role string) (models.User, error)
	loginFn    func(ctx context.Context, email, password string) (string, error)
}

func (m authServiceMock) Register(ctx context.Context, email, password, role string) (models.User, error) {
	return m.registerFn(ctx, email, password, role)
}
func (m authServiceMock) Login(ctx context.Context, email, password string) (string, error) {
	return m.loginFn(ctx, email, password)
}

type roomServiceMock struct {
	createFn func(ctx context.Context, name string, description *string, capacity *int) (models.Room, error)
	listFn   func(ctx context.Context) ([]models.Room, error)
}

func (m roomServiceMock) ListRooms(ctx context.Context) ([]models.Room, error) {
	return m.listFn(ctx)
}
func (m roomServiceMock) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (models.Room, error) {
	return m.createFn(ctx, name, description, capacity)
}

type bookingServiceMock struct {
	createFn func(ctx context.Context, userID, slotID string, withLink bool) (models.Booking, error)
}

func (m bookingServiceMock) Create(ctx context.Context, userID, slotID string, withLink bool) (models.Booking, error) {
	return m.createFn(ctx, userID, slotID, withLink)
}
func (m bookingServiceMock) Cancel(ctx context.Context, bookingID, userID string) (models.Booking, error) {
	return models.Booking{}, nil
}
func (m bookingServiceMock) My(ctx context.Context, userID string) ([]models.Booking, error) {
	return nil, nil
}
func (m bookingServiceMock) List(ctx context.Context, page, pageSize int) ([]models.Booking, int, error) {
	return nil, 0, nil
}

type slotServiceMock struct {
	getFn func(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error)
}

func (m slotServiceMock) GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	return m.getFn(ctx, roomID, date)
}

func TestRegisterInvalidBody(t *testing.T) {
	h := Register(authServiceMock{
		registerFn: func(ctx context.Context, email, password, role string) (models.User, error) {
			return models.User{}, nil
		},
		loginFn: func(ctx context.Context, email, password string) (string, error) { return "", nil },
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	assertErrorCode(t, rec.Body, "INVALID_REQUEST")
}

func TestRegisterSuccess(t *testing.T) {
	h := Register(authServiceMock{
		registerFn: func(ctx context.Context, email, password, role string) (models.User, error) {
			return models.User{ID: "u1", Email: email, Role: role, CreatedAt: time.Now().UTC()}, nil
		},
		loginFn: func(ctx context.Context, email, password string) (string, error) { return "", nil },
	})

	reqBody := `{"email":"user@example.com","password":"123456","role":"admin"}`
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestLoginUnauthorized(t *testing.T) {
	h := Login(authServiceMock{
		registerFn: func(ctx context.Context, email, password, role string) (models.User, error) {
			return models.User{}, nil
		},
		loginFn: func(ctx context.Context, email, password string) (string, error) {
			return "", authservice.ErrInvalidCredential
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"x@y.z","password":"bad"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	assertErrorCode(t, rec.Body, "UNAUTHORIZED")
}

func TestCreateRoomInvalidBody(t *testing.T) {
	h := CreateRoom(roomServiceMock{
		createFn: func(ctx context.Context, name string, description *string, capacity *int) (models.Room, error) {
			return models.Room{}, nil
		},
		listFn: func(ctx context.Context) ([]models.Room, error) { return nil, nil },
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateBookingStatusMapping(t *testing.T) {
	h := CreateBooking(bookingServiceMock{
		createFn: func(ctx context.Context, userID, slotID string, withLink bool) (models.Booking, error) {
			return models.Booking{}, bookingservice.ErrSlotNotFound
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(`{"slotId":"s1"}`))
	req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDCtxKey, "u1"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	assertErrorCode(t, rec.Body, "SLOT_NOT_FOUND")
}

func TestCreateBookingSuccess(t *testing.T) {
	h := CreateBooking(bookingServiceMock{
		createFn: func(ctx context.Context, userID, slotID string, withLink bool) (models.Booking, error) {
			return models.Booking{ID: "b1", UserID: userID, SlotID: slotID, Status: "active", CreatedAt: time.Now().UTC()}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(`{"slotId":"s1"}`))
	req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDCtxKey, "u1"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestListSlotsInvalidDate(t *testing.T) {
	h := ListSlots(slotServiceMock{
		getFn: func(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) { return nil, nil },
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/r1/slots/list?date=bad", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func assertErrorCode(t *testing.T, body *bytes.Buffer, expected string) {
	t.Helper()
	var payload map[string]map[string]string
	if err := json.Unmarshal(body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	got := payload["error"]["code"]
	if got != expected {
		t.Fatalf("expected error code %s, got %s", expected, got)
	}
}

func TestWriteAPIErrorShape(t *testing.T) {
	rec := httptest.NewRecorder()
	writeAPIError(rec, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	data, _ := io.ReadAll(resp.Body)
	var parsed map[string]map[string]string
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if parsed["error"]["code"] != "INVALID_REQUEST" {
		t.Fatalf("unexpected error code")
	}
}
