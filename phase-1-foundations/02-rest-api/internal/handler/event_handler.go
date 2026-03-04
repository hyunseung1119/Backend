package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hyunseung1119/backend-phase1/internal/model"
)

// CreateEvent handles POST /api/v1/events
func (h *Handler) CreateEvent(c *gin.Context) {
	var req model.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, model.ErrBadRequest(err.Error()))
		return
	}

	event, appErr := h.eventSvc.CreateEvent(c.Request.Context(), req)
	if appErr != nil {
		respondError(c, appErr)
		return
	}

	c.JSON(http.StatusCreated, event)
}

// GetEvent handles GET /api/v1/events/:id
func (h *Handler) GetEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, model.ErrBadRequest("invalid event id"))
		return
	}

	event, appErr := h.eventSvc.GetEvent(c.Request.Context(), id)
	if appErr != nil {
		respondError(c, appErr)
		return
	}

	c.JSON(http.StatusOK, event)
}

// ListEvents handles GET /api/v1/events
func (h *Handler) ListEvents(c *gin.Context) {
	var params model.PaginationParams
	if err := c.ShouldBindQuery(&params); err != nil {
		respondError(c, model.ErrBadRequest(err.Error()))
		return
	}

	result, appErr := h.eventSvc.ListEvents(c.Request.Context(), params)
	if appErr != nil {
		respondError(c, appErr)
		return
	}

	c.JSON(http.StatusOK, result)
}

// UpdateEvent handles PUT /api/v1/events/:id
func (h *Handler) UpdateEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, model.ErrBadRequest("invalid event id"))
		return
	}

	var req model.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, model.ErrBadRequest(err.Error()))
		return
	}

	event, appErr := h.eventSvc.UpdateEvent(c.Request.Context(), id, req)
	if appErr != nil {
		respondError(c, appErr)
		return
	}

	c.JSON(http.StatusOK, event)
}

// DeleteEvent handles DELETE /api/v1/events/:id
func (h *Handler) DeleteEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, model.ErrBadRequest("invalid event id"))
		return
	}

	if appErr := h.eventSvc.DeleteEvent(c.Request.Context(), id); appErr != nil {
		respondError(c, appErr)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "event deleted"})
}
