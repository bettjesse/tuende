package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/service"
)

// Auth handlers

func (r *Router) register(c *gin.Context) {
	var input service.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := r.authService.Register(input)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	createdResponse(c, resp)
}

func (r *Router) login(c *gin.Context) {
	var input service.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := r.authService.Login(input)
	if err != nil {
		errorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	successResponse(c, resp)
}

func (r *Router) getMe(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	user, err := r.authService.GetUser(userID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	successResponse(c, user)
}

type updateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r *Router) updateMe(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	var input updateProfileRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := r.authService.UpdateUser(userID, input.Name, input.Email)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	successResponse(c, user)
}
