package usecase

import (
	"errors"
	"streaming/internal/domain"
	"streaming/internal/ports"
)

func CreateJob(repo ports.JobRepository, job *domain.Job) error {
	// business validation: name length
	if job == nil {
		return errors.New("job is nil")
	}
	if len(job.Name) < 3 {
		return errors.New("job name must be at least 3 characters")
	}

	// business validation: unique name
	jobs, err := repo.GetAll()
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if j.Name == job.Name {
			return errors.New("job name already exists")
		}
	}

	return repo.Create(job)
}
