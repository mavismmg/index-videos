package handlers

import (
	"net/http"

	"streaming/internal/domain"
	"streaming/internal/handlers/dto"
	"streaming/internal/handlers/validators"
	"streaming/internal/ports"
	"streaming/internal/usecase"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	Repo ports.JobRepository
}

func NewJobHandler(repo ports.JobRepository) *JobHandler {
	return &JobHandler{Repo: repo}
}

func (h *JobHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/jobs", h.Create)
	r.GET("/jobs", h.List)
}

func (h *JobHandler) Create(c *gin.Context) {
	var req dto.JobCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validators.ValidateJobCreate(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": validators.FormatValidationError(err)})
		return
	}

	job := &domain.Job{Name: req.Name, Status: "created"}
	if err := usecase.CreateJob(h.Repo, job); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := dto.JobResponse{ID: job.ID, Name: job.Name, Status: job.Status}
	c.JSON(http.StatusCreated, resp)
}

func (h *JobHandler) List(c *gin.Context) {
	jobs, err := h.Repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, jobs)
}
