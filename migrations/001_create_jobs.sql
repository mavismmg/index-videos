-- Create jobs table used by API
CREATE TABLE IF NOT EXISTS jobs (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- optional index on status
CREATE INDEX IF NOT EXISTS jobs_status_idx ON jobs (status);
