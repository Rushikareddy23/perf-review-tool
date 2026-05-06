-- All passwords below are bcrypt of "password"
INSERT INTO users (email, full_name, password_hash, role, job_title) VALUES
  ('admin@example.com',   'Hema Admin',   '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin',   'HR Admin'),
  ('manager@example.com', 'Maya Manager', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'manager', 'Engineering Manager')
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (email, full_name, password_hash, role, manager_id, job_title)
SELECT 'employee@example.com', 'Eshan Employee',
       '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'employee',
       (SELECT id FROM users WHERE email='manager@example.com'),
       'Software Engineer'
ON CONFLICT (email) DO NOTHING;

INSERT INTO goals (owner_id, type, title, description, status, progress, target_value, due_date)
SELECT u.id, 'kpi', 'Ship 5 features this quarter',
       'Maintain a steady throughput by completing 5 production-quality features by Q3 end.',
       'in_progress', 40, '5 features', current_date + interval '60 days'
FROM users u WHERE u.email='employee@example.com'
ON CONFLICT DO NOTHING;

INSERT INTO goals (owner_id, type, title, description, status, progress)
SELECT u.id, 'learning', 'Complete distributed systems course',
       'Finish the MIT 6.824 course and pass the lab assignments.',
       'in_progress', 25
FROM users u WHERE u.email='employee@example.com'
ON CONFLICT DO NOTHING;
