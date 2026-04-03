DROP INDEX IF EXISTS idx_bookings_user;
DROP INDEX IF EXISTS idx_slots_room_time;
DROP INDEX IF EXISTS unique_active_booking_per_slot;

DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS users;