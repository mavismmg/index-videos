package usecase

import (
	"fmt"
	"time"

	"streaming/internal/domain"
	"streaming/internal/ports"
)

func TranscribeAndSave(repo ports.JobRepository, tr ports.Transcriber, videoID int, filePath string) (*domain.Transcript, error) {
	text, segments, err := tr.Transcribe(filePath)
	if err != nil {
		return nil, fmt.Errorf("transcribe: %w", err)
	}
	t := &domain.Transcript{
		VideoID:   videoID,
		Content:   text,
		Segments:  segments,
		CreatedAt: time.Now(),
	}
	if err := repo.SaveTranscript(t); err != nil {
		return nil, fmt.Errorf("save transcript: %w", err)
	}
	return t, nil
}
