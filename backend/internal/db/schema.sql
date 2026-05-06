CREATE TABLE IF NOT EXISTS users (
  id              BIGSERIAL PRIMARY KEY,
  email           TEXT UNIQUE NOT NULL,
  full_name       TEXT NOT NULL,
  password_hash   TEXT NOT NULL,
  role            TEXT NOT NULL CHECK (role IN ('admin','manager','employee')),
  manager_id      BIGINT REFERENCES users(id) ON DELETE SET NULL,
  job_title       TEXT NOT NULL DEFAULT '',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS goals (
  id              BIGSERIAL PRIMARY KEY,
  owner_id        BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  type            TEXT NOT NULL CHECK (type IN ('kpi','project','learning','behavioral')),
  title           TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  target_value    TEXT NOT NULL DEFAULT '',
  status          TEXT NOT NULL DEFAULT 'not_started' CHECK (status IN ('not_started','in_progress','at_risk','completed')),
  due_date        DATE,
  progress        INT  NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_goals_owner ON goals(owner_id);

CREATE TABLE IF NOT EXISTS reviews (
  id              BIGSERIAL PRIMARY KEY,
  employee_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  reviewer_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  template        TEXT NOT NULL CHECK (template IN ('quarterly','annual','probation','promotion')),
  status          TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','submitted','approved')),
  overall_rating  INT  NOT NULL DEFAULT 0,
  strengths       TEXT NOT NULL DEFAULT '',
  improvements    TEXT NOT NULL DEFAULT '',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  submitted_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_reviews_employee ON reviews(employee_id);
