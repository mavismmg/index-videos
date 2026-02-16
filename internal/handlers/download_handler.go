package handlers

import (
	"net/http"

	"streaming/internal/handlers/dto"
	"streaming/internal/handlers/validators"
	"streaming/internal/ports"

	"github.com/gin-gonic/gin"
)

type DownloadHandler struct {
	Q ports.Queue
}

func NewDownloadHandler(q ports.Queue) *DownloadHandler {
	return &DownloadHandler{Q: q}
}

func (h *DownloadHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/download", h.Download)
}

func (h *DownloadHandler) Download(c *gin.Context) {
	var req dto.DownloadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validators.ValidateDownloadRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": validators.FormatValidationError(err)})
		return
	}

	if err := h.Q.Enqueue(req.URL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Download started"})
}
