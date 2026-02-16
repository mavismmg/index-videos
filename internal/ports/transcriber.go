package ports

import "streaming/internal/domain"

type Transcriber interface {
	// Transcribe returns the full transcription text and an array of segments with timestamps.
	Transcribe(filePath string) (string, []domain.Snippet, error)
}
