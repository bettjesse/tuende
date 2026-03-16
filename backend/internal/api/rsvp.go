package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RSVP handlers

type createRSVPRequest struct {
	// Phone number for M-Pesa payment (optional, can be provided at payment time)
	Phone string `json:"phone"`
}

func (r *Router) createRSVP(c *gin.Context) {
	hangoutID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid hangout ID")
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	rsvp, err := r.rsvpService.CreateRSVP(hangoutID, userID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	createdResponse(c, rsvp)
}

func (r *Router) getHangoutRSVPs(c *gin.Context) {
	hangoutID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid hangout ID")
		return
	}

	rsvps, err := r.rsvpService.GetByHangout(hangoutID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to fetch RSVPs")
		return
	}

	successResponse(c, rsvps)
}

func (r *Router) cancelRSVP(c *gin.Context) {
	rsvpID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid RSVP ID")
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	if err := r.rsvpService.Cancel(rsvpID, userID); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	successResponse(c, gin.H{"cancelled": true})
}
