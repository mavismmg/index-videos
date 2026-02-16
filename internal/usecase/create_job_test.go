package usecase

import (
	"testing"
	"time"

	"streaming/internal/domain"
	"streaming/internal/mocks"

	"github.com/golang/mock/gomock"
)

type jobRepositoryMock struct {
	*mocks.MockJobRepository
}

func (m *jobRepositoryMock) GetTranscriptByVideoID(videoID int) (*domain.Transcript, error) {
	return nil, nil
}

func (m *jobRepositoryMock) SaveTranscript(transcript *domain.Transcript) error {
	return nil
}

func (m *jobRepositoryMock) SearchTranscript(videoID int, query string) ([]domain.Snippet, error) {
	return nil, nil
}

func TestCreateJob_BusinessValidation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := &jobRepositoryMock{mocks.NewMockJobRepository(ctrl)}

	// duplicate name -> GetAll returns existing job
	mockRepo.EXPECT().GetAll().Return([]domain.Job{{Name: "exists"}}, nil).Times(1)
	j := &domain.Job{Name: "exists", Status: "created"}
	if err := CreateJob(mockRepo, j); err == nil {
		t.Fatal("expected error for duplicate name")
	}

	// short name -> validation fails before GetAll, no expectations needed
	j2 := &domain.Job{Name: "ab", Status: "created"}
	if err := CreateJob(mockRepo, j2); err == nil {
		t.Fatal("expected error for short name")
	}

	// ok -> expect GetAll (to check uniqueness) and Create
	mockRepo.EXPECT().GetAll().Return([]domain.Job{}, nil).Times(1)
	mockRepo.EXPECT().Create(gomock.Any()).DoAndReturn(func(job *domain.Job) error {
		job.ID = 1
		job.CreatedAt = time.Now()
		return nil
	}).Times(1)

	j3 := &domain.Job{Name: "new job", Status: "created"}
	if err := CreateJob(mockRepo, j3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
