package repository

import (
	"crypto/rand"
	"encoding/base32"
	"strings"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"gorm.io/gorm"
)

type HangoutRepository struct {
	db *gorm.DB
}

func NewHangoutRepository(db *gorm.DB) *HangoutRepository {
	return &HangoutRepository{db: db}
}

func (r *HangoutRepository) Create(hangout *model.Hangout) error {
	// Generate share code if not set
	if hangout.ShareCode == "" {
		code, err := generateShareCode()
		if err != nil {
			return err
		}
		hangout.ShareCode = code
	}
	return r.db.Create(hangout).Error
}

func (r *HangoutRepository) FindByID(id uuid.UUID) (*model.Hangout, error) {
	var hangout model.Hangout
	err := r.db.
		Preload("Event").
		Preload("Creator").
		Preload("RSVPs").
		Preload("RSVPs.User").
		First(&hangout, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &hangout, nil
}

func (r *HangoutRepository) FindByShareCode(code string) (*model.Hangout, error) {
	var hangout model.Hangout
	err := r.db.
		Preload("Event").
		Preload("Creator").
		Preload("RSVPs").
		Preload("RSVPs.User").
		First(&hangout, "share_code = ?", code).Error
	if err != nil {
		return nil, err
	}
	return &hangout, nil
}

func (r *HangoutRepository) FindByUserID(userID uuid.UUID, limit, offset int) ([]model.Hangout, error) {
	var hangouts []model.Hangout
	err := r.db.
		Preload("Event").
		Preload("RSVPs").
		Where("created_by = ?", userID).
		Order("hangout_date DESC").
		Limit(limit).
		Offset(offset).
		Find(&hangouts).Error
	return hangouts, err
}

func (r *HangoutRepository) FindUserParticipating(userID uuid.UUID, limit, offset int) ([]model.Hangout, error) {
	var hangouts []model.Hangout
	err := r.db.
		Preload("Event").
		Preload("Creator").
		Preload("RSVPs").
		Joins("JOIN rsvps ON rsvps.hangout_id = hangouts.id").
		Where("rsvps.user_id = ? AND rsvps.status = ?", userID, model.RSVPStatusPaid).
		Order("hangout_date DESC").
		Limit(limit).
		Offset(offset).
		Find(&hangouts).Error
	return hangouts, err
}

func (r *HangoutRepository) Update(hangout *model.Hangout) error {
	return r.db.Save(hangout).Error
}

func (r *HangoutRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Hangout{}, "id = ?", id).Error
}

func (r *HangoutRepository) GetRSVPCount(hangoutID uuid.UUID, status model.RSVPStatus) (int64, error) {
	var count int64
	err := r.db.Model(&model.RSVP{}).
		Where("hangout_id = ? AND status = ?", hangoutID, status).
		Count(&count).Error
	return count, err
}

// generateShareCode creates a unique 6-character code for sharing
func generateShareCode() (string, error) {
	b := make([]byte, 4)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	code := base32.StdEncoding.EncodeToString(b)
	// Remove padding and take first 6 chars
	code = strings.TrimRight(code, "=")
	if len(code) > 6 {
		code = code[:6]
	}
	return strings.ToLower(code), nil
}
