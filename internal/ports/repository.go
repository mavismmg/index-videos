package ports

import "streaming/internal/domain"

//go:generate mockgen -source=repository.go -destination=../mocks/gomock_repository_mock.go -package=mocks

type JobRepository interface {
	Create(job *domain.Job) error
	GetAll() ([]domain.Job, error)

	// Transcript persistence/search with segments
	SaveTranscript(t *domain.Transcript) error
	GetTranscriptByVideoID(videoID int) (*domain.Transcript, error)
	SearchTranscript(videoID int, query string) ([]domain.Snippet, error)
}
