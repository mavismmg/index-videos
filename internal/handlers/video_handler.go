package handlers

import (
	"net/http"
	"strconv"

	"streaming/internal/ports"
	"streaming/internal/usecase"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	Repo        ports.JobRepository
	Transcriber ports.Transcriber
}

func NewVideoHandler(repo ports.JobRepository, tr ports.Transcriber) *VideoHandler {
	return &VideoHandler{Repo: repo, Transcriber: tr}
}

func (h *VideoHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/videos/:id/transcribe", h.Transcribe)
	r.GET("/videos/:id/search", h.Search)
}

type transcribeRequest struct {
	Filepath string `json:"filepath"` // local file path for quick testing
	// URL string `json:"url"` // future: support URL download
}

// POST /videos/:id/transcribe
func (h *VideoHandler) Transcribe(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid video id"})
		return
	}

	var req transcribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Filepath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filepath is required for now"})
		return
	}

	if h.Transcriber == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "transcriber not configured"})
		return
	}

	if h.Repo == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "repository not configured"})
		return
	}

	t, err := usecase.TranscribeAndSave(h.Repo, h.Transcriber, id, req.Filepath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// GET /videos/:id/search?q=palavra
func (h *VideoHandler) Search(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid video id"})
		return
	}
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing query param q"})
		return
	}

	snippets, err := h.Repo.SearchTranscript(id, q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, snippets)
}
