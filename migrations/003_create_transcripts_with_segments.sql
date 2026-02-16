CREATE TABLE IF NOT EXISTS transcripts (
  id SERIAL PRIMARY KEY,
  video_id INTEGER NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS transcript_segments (
  id SERIAL PRIMARY KEY,
  transcript_id INTEGER NOT NULL REFERENCES transcripts(id) ON DELETE CASCADE,
  start_seconds DOUBLE PRECISION NOT NULL,
  end_seconds DOUBLE PRECISION NOT NULL,
  text TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS transcripts_content_idx ON transcripts USING GIN (to_tsvector('portuguese', content));
CREATE INDEX IF NOT EXISTS transcript_segments_text_idx ON transcript_segments USING GIN (to_tsvector('portuguese', text));
