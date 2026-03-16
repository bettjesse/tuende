package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"github.com/jessebett/tuende/internal/service"
)

// Response helpers
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func successResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Success: true, Data: data})
}

func createdResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{Success: true, Data: data})
}

func errorResponse(c *gin.Context, status int, message string) {
	c.JSON(status, Response{Success: false, Error: message})
}

// Event handlers

func (r *Router) listEvents(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	category := c.Query("category")

	var events []model.Event
	var err error

	if category != "" {
		events, err = r.eventService.GetByCategory(model.Category(category), limit, offset)
	} else {
		events, err = r.eventService.GetUpcoming(limit, offset)
	}

	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to fetch events")
		return
	}

	successResponse(c, events)
}

func (r *Router) getFeaturedEvents(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	events, err := r.eventService.GetFeatured(limit)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to fetch featured events")
		return
	}

	successResponse(c, events)
}

func (r *Router) getWeekendEvents(c *gin.Context) {
	events, err := r.eventService.GetThisWeekend()
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to fetch weekend events")
		return
	}

	successResponse(c, events)
}

func (r *Router) getEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid event ID")
		return
	}

	event, err := r.eventService.GetByID(id)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "Event not found")
		return
	}

	successResponse(c, event)
}

func (r *Router) createEvent(c *gin.Context) {
	var input service.CreateEventInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	event, err := r.eventService.Create(input)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	createdResponse(c, event)
}

func (r *Router) updateEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid event ID")
		return
	}

	var input service.CreateEventInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	event, err := r.eventService.Update(id, input)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	successResponse(c, event)
}

func (r *Router) deleteEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid event ID")
		return
	}

	if err := r.eventService.Delete(id); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	successResponse(c, gin.H{"deleted": true})
}
