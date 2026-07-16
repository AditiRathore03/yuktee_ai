package handler

import (
	"net/http"

	"yuktee-lead-engine/models"
	"yuktee-lead-engine/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LeadHandler struct {
	DB  *gorm.DB
	Sim *service.Simulator
}

type CreateLeadRequest struct {
	Name   string `json:"name" binding:"required"`
	Phone  string `json:"phone" binding:"required"`
	Source string `json:"source" binding:"required"`
}

func (h *LeadHandler) CreateLead(c *gin.Context) {
	var req CreateLeadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	lead := models.Lead{
		ID:     uuid.New(),
		Name:   req.Name,
		Phone:  req.Phone,
		Source: req.Source,
	}

	if err := h.DB.Create(&lead).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create lead"})
		return
	}

	// Trigger async signal simulation (goroutines run in background)
	h.Sim.Simulate(lead.ID)

	c.JSON(http.StatusAccepted, gin.H{
		"id":      lead.ID,
		"message": "Lead ingested, signals being collected",
	})
}

func (h *LeadHandler) GetLead(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	var lead models.Lead
	if err := h.DB.First(&lead, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found"})
		return
	}

	var signals []models.Signal
	h.DB.Where("lead_id = ?", id).Order("created_at asc").Find(&signals)

	var transitions []models.StateTransition
	h.DB.Where("lead_id = ?", id).Order("created_at asc").Find(&transitions)

	c.JSON(http.StatusOK, gin.H{
		"lead":              lead,
		"signals":           signals,
		"state_transitions": transitions,
	})
}
