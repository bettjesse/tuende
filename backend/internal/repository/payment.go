package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *model.Payment) error {
	return r.db.Create(payment).Error
}

func (r *PaymentRepository) FindByID(id uuid.UUID) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.
		Preload("User").
		Preload("RSVP").
		First(&payment, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepository) FindByCheckoutRequestID(checkoutID string) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.
		Preload("RSVP").
		First(&payment, "checkout_request_id = ?", checkoutID).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepository) FindByUserID(userID uuid.UUID, limit, offset int) ([]model.Payment, error) {
	var payments []model.Payment
	err := r.db.
		Preload("RSVP").
		Preload("RSVP.Hangout").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&payments).Error
	return payments, err
}

func (r *PaymentRepository) Update(payment *model.Payment) error {
	return r.db.Save(payment).Error
}

func (r *PaymentRepository) UpdateStatus(id uuid.UUID, status model.PaymentStatus, receipt string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if status == model.PaymentStatusCompleted {
		now := time.Now()
		updates["completed_at"] = &now
		updates["mpesa_receipt"] = receipt
	}
	return r.db.Model(&model.Payment{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *PaymentRepository) MarkCompleted(checkoutRequestID, receipt string) error {
	now := time.Now()
	return r.db.Model(&model.Payment{}).
		Where("checkout_request_id = ?", checkoutRequestID).
		Updates(map[string]interface{}{
			"status":        model.PaymentStatusCompleted,
			"completed_at":  &now,
			"mpesa_receipt": receipt,
		}).Error
}

func (r *PaymentRepository) MarkFailed(checkoutRequestID string) error {
	return r.db.Model(&model.Payment{}).
		Where("checkout_request_id = ?", checkoutRequestID).
		Update("status", model.PaymentStatusFailed).Error
}

func (r *PaymentRepository) FindPendingByRSVP(rsvpID uuid.UUID) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.
		Where("rsvp_id = ? AND status = ?", rsvpID, model.PaymentStatusPending).
		First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}
