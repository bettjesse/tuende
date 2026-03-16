package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"gorm.io/gorm"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(event *model.Event) error {
	return r.db.Create(event).Error
}

func (r *EventRepository) FindByID(id uuid.UUID) (*model.Event, error) {
	var event model.Event
	err := r.db.Preload("Organizer").First(&event, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *EventRepository) FindAll(limit, offset int) ([]model.Event, error) {
	var events []model.Event
	err := r.db.
		Order("event_date ASC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	return events, err
}

func (r *EventRepository) FindUpcoming(limit, offset int) ([]model.Event, error) {
	var events []model.Event
	err := r.db.
		Where("event_date >= ?", time.Now().Format("2006-01-02")).
		Order("event_date ASC, event_time ASC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	return events, err
}

func (r *EventRepository) FindByCategory(category model.Category, limit, offset int) ([]model.Event, error) {
	var events []model.Event
	err := r.db.
		Where("category = ? AND event_date >= ?", category, time.Now().Format("2006-01-02")).
		Order("event_date ASC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	return events, err
}

func (r *EventRepository) FindFeatured(limit int) ([]model.Event, error) {
	var events []model.Event
	err := r.db.
		Where("is_featured = ? AND event_date >= ?", true, time.Now().Format("2006-01-02")).
		Order("event_date ASC").
		Limit(limit).
		Find(&events).Error
	return events, err
}

func (r *EventRepository) FindThisWeekend() ([]model.Event, error) {
	now := time.Now()
	// Find the next Saturday
	daysUntilSaturday := (6 - int(now.Weekday()) + 7) % 7
	if daysUntilSaturday == 0 && now.Hour() >= 18 {
		daysUntilSaturday = 7
	}
	saturday := now.AddDate(0, 0, daysUntilSaturday)
	sunday := saturday.AddDate(0, 0, 1)

	var events []model.Event
	err := r.db.
		Where("event_date >= ? AND event_date <= ?", 
			saturday.Format("2006-01-02"), 
			sunday.Format("2006-01-02")).
		Order("event_date ASC, event_time ASC").
		Find(&events).Error
	return events, err
}

func (r *EventRepository) Update(event *model.Event) error {
	return r.db.Save(event).Error
}

func (r *EventRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Event{}, "id = ?", id).Error
}

func (r *EventRepository) DecrementSpots(id uuid.UUID) error {
	return r.db.Model(&model.Event{}).
		Where("id = ? AND spots_remaining > 0", id).
		UpdateColumn("spots_remaining", gorm.Expr("spots_remaining - 1")).
		Error
}

func (r *EventRepository) IncrementSpots(id uuid.UUID) error {
	return r.db.Model(&model.Event{}).
		Where("id = ?", id).
		UpdateColumn("spots_remaining", gorm.Expr("spots_remaining + 1")).
		Error
}
