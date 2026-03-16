package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"github.com/jessebett/tuende/internal/repository"
	"github.com/jessebett/tuende/pkg/mpesa"
)

type PaymentService struct {
	paymentRepo *repository.PaymentRepository
	rsvpRepo    *repository.RSVPRepository
	hangoutRepo *repository.HangoutRepository
	mpesaClient *mpesa.Client
}

func NewPaymentService(
	paymentRepo *repository.PaymentRepository,
	rsvpRepo *repository.RSVPRepository,
	hangoutRepo *repository.HangoutRepository,
	mpesaClient *mpesa.Client,
) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		rsvpRepo:    rsvpRepo,
		hangoutRepo: hangoutRepo,
		mpesaClient: mpesaClient,
	}
}

type InitiatePaymentInput struct {
	RSVPID uuid.UUID `json:"rsvp_id" binding:"required"`
	Phone  string    `json:"phone" binding:"required"` // Format: 254XXXXXXXXX
}

func (s *PaymentService) InitiatePayment(input InitiatePaymentInput, userID uuid.UUID) (*model.Payment, error) {
	// Get RSVP
	rsvp, err := s.rsvpRepo.FindByID(input.RSVPID)
	if err != nil {
		return nil, errors.New("RSVP not found")
	}

	if rsvp.UserID != userID {
		return nil, errors.New("not authorized")
	}

	if rsvp.Status == model.RSVPStatusPaid {
		return nil, errors.New("already paid")
	}

	// Get hangout for amount
	hangout, err := s.hangoutRepo.FindByID(rsvp.HangoutID)
	if err != nil {
		return nil, errors.New("hangout not found")
	}

	amount := hangout.PricePerPerson

	// Create payment record
	payment := &model.Payment{
		RSVPID:     &input.RSVPID,
		UserID:     userID,
		Amount:     amount,
		MpesaPhone: input.Phone,
		Status:     model.PaymentStatusPending,
	}

	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, err
	}

	// Initiate M-Pesa STK Push
	if s.mpesaClient != nil {
		// Real M-Pesa flow
		stkResp, err := s.mpesaClient.STKPush(mpesa.STKPushRequest{
			Phone:       input.Phone,
			Amount:      amount,
			Reference:   hangout.ShareCode,
			Description: "Tuende: " + hangout.Title,
		})
		if err != nil {
			s.paymentRepo.UpdateStatus(payment.ID, model.PaymentStatusFailed, "")
			return nil, err
		}

		payment.CheckoutRequestID = stkResp.CheckoutRequestID
		s.paymentRepo.Update(payment)
	} else {
		// Simulation mode — auto-complete payment after 2 seconds
		// Mimics the real flow: STK push → user enters PIN → callback
		fakeReceipt := fmt.Sprintf("SIM%s%04d", time.Now().Format("20060102"), rand.Intn(10000))
		payment.CheckoutRequestID = fmt.Sprintf("sim_%s", payment.ID.String()[:8])
		s.paymentRepo.Update(payment)

		go func(paymentID uuid.UUID, rsvpID *uuid.UUID, receipt string) {
			time.Sleep(2 * time.Second) // Simulate M-Pesa processing delay

			now := time.Now()
			s.paymentRepo.UpdateStatus(paymentID, model.PaymentStatusCompleted, receipt)
			_ = now // completed_at handled by UpdateStatus

			// Update RSVP status to paid
			if rsvpID != nil {
				s.rsvpRepo.LinkPayment(*rsvpID, paymentID)
			}
		}(payment.ID, payment.RSVPID, fakeReceipt)
	}

	return payment, nil
}

func (s *PaymentService) HandleCallback(callback mpesa.CallbackData) error {
	if callback.ResultCode != 0 {
		// Payment failed
		return s.paymentRepo.MarkFailed(callback.CheckoutRequestID)
	}

	// Payment successful
	err := s.paymentRepo.MarkCompleted(callback.CheckoutRequestID, callback.MpesaReceiptNumber)
	if err != nil {
		return err
	}

	// Update RSVP status
	payment, err := s.paymentRepo.FindByCheckoutRequestID(callback.CheckoutRequestID)
	if err != nil {
		return err
	}

	if payment.RSVPID != nil {
		return s.rsvpRepo.LinkPayment(*payment.RSVPID, payment.ID)
	}

	return nil
}

func (s *PaymentService) GetByID(id uuid.UUID) (*model.Payment, error) {
	return s.paymentRepo.FindByID(id)
}

func (s *PaymentService) GetUserPayments(userID uuid.UUID, limit, offset int) ([]model.Payment, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.paymentRepo.FindByUserID(userID, limit, offset)
}

func (s *PaymentService) CheckStatus(paymentID uuid.UUID) (*model.Payment, error) {
	payment, err := s.paymentRepo.FindByID(paymentID)
	if err != nil {
		return nil, err
	}

	// If still pending and we have M-Pesa client, query status
	if payment.Status == model.PaymentStatusPending && s.mpesaClient != nil {
		status, err := s.mpesaClient.QuerySTKStatus(payment.CheckoutRequestID)
		if err == nil {
			if status.ResultCode == 0 {
				s.paymentRepo.MarkCompleted(payment.CheckoutRequestID, status.MpesaReceiptNumber)
				payment.Status = model.PaymentStatusCompleted

				// Update RSVP
				if payment.RSVPID != nil {
					s.rsvpRepo.LinkPayment(*payment.RSVPID, payment.ID)
				}
			} else if status.ResultCode != 1032 { // 1032 = request cancelled by user (still pending)
				s.paymentRepo.MarkFailed(payment.CheckoutRequestID)
				payment.Status = model.PaymentStatusFailed
			}
		}
	}

	return payment, nil
}
