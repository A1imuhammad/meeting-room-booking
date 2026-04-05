INSERT INTO users (id, email, role, password_hash)
VALUES
  ('00000000-0000-0000-0000-000000000001', 'admin@dummy.local', 'admin', NULL),
  ('00000000-0000-0000-0000-000000000002', 'user@dummy.local', 'user', NULL)
ON CONFLICT (id) DO UPDATE
SET email = EXCLUDED.email,
    role = EXCLUDED.role;

INSERT INTO rooms (id, name, description, capacity)
VALUES
  ('11111111-1111-1111-1111-111111111111', 'Board Room', 'Main meeting room', 10),
  ('22222222-2222-2222-2222-222222222222', 'Daily Room', 'Small stand-up room', 6)
ON CONFLICT (id) DO NOTHING;

INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES
  ('33333333-3333-3333-3333-333333333333', '11111111-1111-1111-1111-111111111111', ARRAY[1,2,3,4,5], '09:00', '18:00'),
  ('44444444-4444-4444-4444-444444444444', '22222222-2222-2222-2222-222222222222', ARRAY[1,2,3,4,5], '10:00', '17:00')
ON CONFLICT (room_id) DO NOTHING;
