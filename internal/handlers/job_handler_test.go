package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"streaming/internal/domain"
	"streaming/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
)

type NewMockJobRepository struct {
	*mocks.MockJobRepository
}

func (m *NewMockJobRepository) GetTranscriptByVideoID(videoID int) (*domain.Transcript, error) {
	return nil, nil
}

func (m *NewMockJobRepository) SaveTranscript(transcript *domain.Transcript) error {
	return nil
}

func (m *NewMockJobRepository) SearchTranscript(videoID int, query string) ([]domain.Snippet, error) {
	return nil, nil
}

func TestJobHandler_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := &NewMockJobRepository{mocks.NewMockJobRepository(ctrl)}
	// Expect GetAll (uniqueness check) and then Create to be called
	mockRepo.EXPECT().GetAll().Return([]domain.Job{}, nil).Times(1)
	mockRepo.EXPECT().Create(gomock.Any()).DoAndReturn(func(job *domain.Job) error {
		job.ID = 42
		job.CreatedAt = time.Now()
		return nil
	}).Times(1)

	gh := NewJobHandler(mockRepo)

	r := gin.New()
	gh.RegisterRoutes(r)

	body := `{"name":"valid job"}`
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201 got %d body=%s", w.Code, w.Body.String())
	}
}
