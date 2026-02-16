package transcriber

import "streaming/internal/domain"

type NoOpTranscriber struct{}

func NewNoopTranscriber() *NoOpTranscriber {
	return &NoOpTranscriber{}
}

func (t *NoOpTranscriber) Transcribe(filePath string) (string, []domain.Snippet, error) {
	return "This is a no-op transcription.", []domain.Snippet{
		{StartSeconds: 0, EndSeconds: 5, Text: "This is a no-op transcription."},
	}, nil
}
