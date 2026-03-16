package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/service"
)

// getUserID extracts the authenticated user's ID from the gin context
func getUserID(c *gin.Context) uuid.UUID {
	return c.MustGet("userID").(uuid.UUID)
}

// Hangout handlers

type createHangoutFromEventRequest struct {
	EventID uuid.UUID `json:"event_id" binding:"required"`
}

func (r *Router) createHangoutFromEvent(c *gin.Context) {
	var req createHangoutFromEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	hangout, err := r.hangoutService.CreateFromEvent(req.EventID, userID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	createdResponse(c, hangout)
}

func (r *Router) createHangout(c *gin.Context) {
	var input service.CreateHangoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	hangout, err := r.hangoutService.CreateCustom(input, userID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	createdResponse(c, hangout)
}

func (r *Router) getHangoutByCode(c *gin.Context) {
	code := c.Param("code")

	hangout, err := r.hangoutService.GetByShareCode(code)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "Hangout not found")
		return
	}

	successResponse(c, hangout)
}

func (r *Router) getHangoutByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid hangout ID")
		return
	}

	hangout, err := r.hangoutService.GetByID(id)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "Hangout not found")
		return
	}

	successResponse(c, hangout)
}

func (r *Router) getMyHangouts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	hangouts, err := r.hangoutService.GetUserHangouts(userID, limit, offset)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to fetch hangouts")
		return
	}

	successResponse(c, hangouts)
}

func (r *Router) updateHangout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid hangout ID")
		return
	}

	var input service.CreateHangoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	hangout, err := r.hangoutService.Update(id, input, userID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	successResponse(c, hangout)
}

func (r *Router) deleteHangout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid hangout ID")
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	if err := r.hangoutService.Delete(id, userID); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	successResponse(c, gin.H{"deleted": true})
}
