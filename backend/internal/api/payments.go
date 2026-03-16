package api

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/service"
	"github.com/jessebett/tuende/pkg/mpesa"
)

// Payment handlers

func (r *Router) initiatePayment(c *gin.Context) {
	var input service.InitiatePaymentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get authenticated user ID from JWT
	userID := getUserID(c)

	payment, err := r.paymentService.InitiatePayment(input, userID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	createdResponse(c, payment)
}

func (r *Router) mpesaCallback(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	callback, err := mpesa.ParseCallback(body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid callback data"})
		return
	}

	if err := r.paymentService.HandleCallback(*callback); err != nil {
		// Log error but return success to M-Pesa
		// M-Pesa will retry on failure response
		c.JSON(http.StatusOK, gin.H{"ResultCode": 0, "ResultDesc": "Success"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ResultCode": 0, "ResultDesc": "Success"})
}

func (r *Router) getPaymentStatus(c *gin.Context) {
	paymentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	payment, err := r.paymentService.CheckStatus(paymentID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "Payment not found")
		return
	}

	successResponse(c, payment)
}
