package repository

import (
	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"gorm.io/gorm"
)

type RSVPRepository struct {
	db *gorm.DB
}

func NewRSVPRepository(db *gorm.DB) *RSVPRepository {
	return &RSVPRepository{db: db}
}

func (r *RSVPRepository) Create(rsvp *model.RSVP) error {
	return r.db.Create(rsvp).Error
}

func (r *RSVPRepository) FindByID(id uuid.UUID) (*model.RSVP, error) {
	var rsvp model.RSVP
	err := r.db.
		Preload("Hangout").
		Preload("User").
		Preload("Payment").
		First(&rsvp, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &rsvp, nil
}

func (r *RSVPRepository) FindByHangoutAndUser(hangoutID, userID uuid.UUID) (*model.RSVP, error) {
	var rsvp model.RSVP
	err := r.db.
		Preload("Payment").
		First(&rsvp, "hangout_id = ? AND user_id = ?", hangoutID, userID).Error
	if err != nil {
		return nil, err
	}
	return &rsvp, nil
}

func (r *RSVPRepository) FindByHangoutID(hangoutID uuid.UUID) ([]model.RSVP, error) {
	var rsvps []model.RSVP
	err := r.db.
		Preload("User").
		Preload("Payment").
		Where("hangout_id = ?", hangoutID).
		Find(&rsvps).Error
	return rsvps, err
}

func (r *RSVPRepository) FindByUserID(userID uuid.UUID) ([]model.RSVP, error) {
	var rsvps []model.RSVP
	err := r.db.
		Preload("Hangout").
		Preload("Payment").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&rsvps).Error
	return rsvps, err
}

func (r *RSVPRepository) Update(rsvp *model.RSVP) error {
	return r.db.Save(rsvp).Error
}

func (r *RSVPRepository) UpdateStatus(id uuid.UUID, status model.RSVPStatus) error {
	return r.db.Model(&model.RSVP{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *RSVPRepository) LinkPayment(rsvpID, paymentID uuid.UUID) error {
	return r.db.Model(&model.RSVP{}).
		Where("id = ?", rsvpID).
		Updates(map[string]interface{}{
			"payment_id": paymentID,
			"status":     model.RSVPStatusPaid,
		}).Error
}

func (r *RSVPRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.RSVP{}, "id = ?", id).Error
}

func (r *RSVPRepository) Exists(hangoutID, userID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&model.RSVP{}).
		Where("hangout_id = ? AND user_id = ?", hangoutID, userID).
		Count(&count).Error
	return count > 0, err
}
