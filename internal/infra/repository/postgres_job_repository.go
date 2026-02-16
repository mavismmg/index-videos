package repository

import (
	"database/sql"
	"streaming/internal/domain"
	"streaming/internal/ports"
)

type PostgresJobRepository struct {
	DB *sql.DB
}

func NewPostgresJobRepository(db *sql.DB) ports.JobRepository {
	return &PostgresJobRepository{DB: db}
}

func (r *PostgresJobRepository) Create(job *domain.Job) error {
	err := r.DB.QueryRow("INSERT INTO jobs (name, status) VALUES ($1, $2) RETURNING id, created_at", job.Name, job.Status).Scan(&job.ID, &job.CreatedAt)
	return err
}

func (r *PostgresJobRepository) GetAll() ([]domain.Job, error) {
	rows, err := r.DB.Query("SELECT id, name, status, created_at FROM jobs")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []domain.Job
	for rows.Next() {
		var job domain.Job
		if err := rows.Scan(&job.ID, &job.Name, &job.Status, &job.CreatedAt); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (r *PostgresJobRepository) SaveTranscript(t *domain.Transcript) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	err = tx.QueryRow("INSERT INTO transcripts (video_id, content, created_at) VALUES ($1, $2, $3) RETURNING id, created_at", t.VideoID, t.Content, t.CreatedAt).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return err
	}

	if len(t.Segments) > 0 {
		stmt, err := tx.Prepare(`INSERT INTO transcript_segments (transcript_id, start_seconds, end_seconds, text) VALUES ($1,$2,$3,$4)`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		for _, s := range t.Segments {
			if _, err := stmt.Exec(t.ID, s.StartSeconds, s.EndSeconds, s.Text); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *PostgresJobRepository) GetTranscriptByVideoID(videoID int) (*domain.Transcript, error) {
	q := `SELECT id, video_id, content, created_at FROM transcripts WHERE video_id = $1 ORDER BY created_at DESC LIMIT 1`
	t := &domain.Transcript{}
	err := r.DB.QueryRow(q, videoID).Scan(&t.ID, &t.VideoID, &t.Content, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return t, nil
}

func (r *PostgresJobRepository) SearchTranscript(videoID int, query string) ([]domain.Snippet, error) {
	q := `
      SELECT ts_headline('portuguese', content, plainto_tsquery('portuguese', $2)) AS excerpt
      FROM transcripts
      WHERE video_id = $1 AND to_tsvector('portuguese', content) @@ plainto_tsquery('portuguese', $2)
      ORDER BY created_at DESC
      LIMIT 5;
    `
	rows, err := r.DB.Query(q, videoID, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Snippet
	for rows.Next() {
		var excerpt string
		if err := rows.Scan(&excerpt); err != nil {
			return nil, err
		}
		out = append(out, domain.Snippet{
			StartSeconds: 0,
			EndSeconds:   0,
			Text:         excerpt,
		})
	}

	return out, nil
}
