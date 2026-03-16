package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"github.com/jessebett/tuende/internal/repository"
)

type EventService struct {
	eventRepo *repository.EventRepository
}

func NewEventService(eventRepo *repository.EventRepository) *EventService {
	return &EventService{eventRepo: eventRepo}
}

type CreateEventInput struct {
	Title        string         `json:"title" binding:"required"`
	Description  string         `json:"description"`
	VenueName    string         `json:"venue_name"`
	VenueAddress string         `json:"venue_address"`
	Latitude     float64        `json:"latitude"`
	Longitude    float64        `json:"longitude"`
	Category     model.Category `json:"category"`
	ImageURL     string         `json:"image_url"`
	Price        float64        `json:"price" binding:"required,gte=0"`
	Capacity     int            `json:"capacity"`
	EventDate    string         `json:"event_date" binding:"required"` // YYYY-MM-DD
	EventTime    string         `json:"event_time"`                     // HH:MM
	IsFeatured   bool           `json:"is_featured"`
	OrganizerID  *uuid.UUID     `json:"organizer_id"`
}

func (s *EventService) Create(input CreateEventInput) (*model.Event, error) {
	eventDate, err := time.Parse("2006-01-02", input.EventDate)
	if err != nil {
		return nil, errors.New("invalid event_date format, use YYYY-MM-DD")
	}

	event := &model.Event{
		Title:          input.Title,
		Description:    input.Description,
		VenueName:      input.VenueName,
		VenueAddress:   input.VenueAddress,
		Latitude:       input.Latitude,
		Longitude:      input.Longitude,
		Category:       input.Category,
		ImageURL:       input.ImageURL,
		Price:          input.Price,
		Capacity:       input.Capacity,
		SpotsRemaining: input.Capacity,
		EventDate:      eventDate,
		EventTime:      input.EventTime,
		IsFeatured:     input.IsFeatured,
		OrganizerID:    input.OrganizerID,
	}

	if err := s.eventRepo.Create(event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *EventService) GetByID(id uuid.UUID) (*model.Event, error) {
	return s.eventRepo.FindByID(id)
}

func (s *EventService) GetUpcoming(limit, offset int) ([]model.Event, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.eventRepo.FindUpcoming(limit, offset)
}

func (s *EventService) GetByCategory(category model.Category, limit, offset int) ([]model.Event, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.eventRepo.FindByCategory(category, limit, offset)
}

func (s *EventService) GetFeatured(limit int) ([]model.Event, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.eventRepo.FindFeatured(limit)
}

func (s *EventService) GetThisWeekend() ([]model.Event, error) {
	return s.eventRepo.FindThisWeekend()
}

func (s *EventService) Update(id uuid.UUID, input CreateEventInput) (*model.Event, error) {
	event, err := s.eventRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.Title != "" {
		event.Title = input.Title
	}
	if input.Description != "" {
		event.Description = input.Description
	}
	if input.VenueName != "" {
		event.VenueName = input.VenueName
	}
	if input.VenueAddress != "" {
		event.VenueAddress = input.VenueAddress
	}
	if input.EventDate != "" {
		eventDate, err := time.Parse("2006-01-02", input.EventDate)
		if err == nil {
			event.EventDate = eventDate
		}
	}
	if input.EventTime != "" {
		event.EventTime = input.EventTime
	}
	if input.Price > 0 {
		event.Price = input.Price
	}
	if input.Category != "" {
		event.Category = input.Category
	}
	if input.ImageURL != "" {
		event.ImageURL = input.ImageURL
	}

	if err := s.eventRepo.Update(event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *EventService) Delete(id uuid.UUID) error {
	return s.eventRepo.Delete(id)
}
