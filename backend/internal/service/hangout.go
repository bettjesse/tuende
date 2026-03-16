package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"github.com/jessebett/tuende/internal/repository"
)

type HangoutService struct {
	hangoutRepo *repository.HangoutRepository
	eventRepo   *repository.EventRepository
	rsvpRepo    *repository.RSVPRepository
}

func NewHangoutService(
	hangoutRepo *repository.HangoutRepository,
	eventRepo *repository.EventRepository,
	rsvpRepo *repository.RSVPRepository,
) *HangoutService {
	return &HangoutService{
		hangoutRepo: hangoutRepo,
		eventRepo:   eventRepo,
		rsvpRepo:    rsvpRepo,
	}
}

type CreateHangoutInput struct {
	EventID        *uuid.UUID `json:"event_id"`
	Title          string     `json:"title" binding:"required"`
	Description    string     `json:"description"`
	Location       string     `json:"location"`
	PricePerPerson float64    `json:"price_per_person"`
	HangoutDate    string     `json:"hangout_date" binding:"required"` // YYYY-MM-DD
	HangoutTime    string     `json:"hangout_time"`                     // HH:MM
	MaxPeople      int        `json:"max_people"`
}

func (s *HangoutService) CreateFromEvent(eventID uuid.UUID, creatorID uuid.UUID) (*model.Hangout, error) {
	event, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		return nil, errors.New("event not found")
	}

	hangout := &model.Hangout{
		EventID:        &eventID,
		Title:          event.Title,
		Description:    event.Description,
		Location:       event.VenueAddress,
		PricePerPerson: event.Price,
		HangoutDate:    event.EventDate,
		HangoutTime:    event.EventTime,
		CreatedBy:      creatorID,
		MaxPeople:      event.Capacity,
	}

	if err := s.hangoutRepo.Create(hangout); err != nil {
		return nil, err
	}

	// Auto-RSVP the creator
	rsvp := &model.RSVP{
		HangoutID: hangout.ID,
		UserID:    creatorID,
		Status:    model.RSVPStatusPending,
	}
	s.rsvpRepo.Create(rsvp)

	return hangout, nil
}

func (s *HangoutService) CreateCustom(input CreateHangoutInput, creatorID uuid.UUID) (*model.Hangout, error) {
	hangoutDate, err := time.Parse("2006-01-02", input.HangoutDate)
	if err != nil {
		return nil, errors.New("invalid hangout_date format, use YYYY-MM-DD")
	}

	hangout := &model.Hangout{
		EventID:        input.EventID,
		Title:          input.Title,
		Description:    input.Description,
		Location:       input.Location,
		PricePerPerson: input.PricePerPerson,
		HangoutDate:    hangoutDate,
		HangoutTime:    input.HangoutTime,
		CreatedBy:      creatorID,
		MaxPeople:      input.MaxPeople,
	}

	if err := s.hangoutRepo.Create(hangout); err != nil {
		return nil, err
	}

	// Auto-RSVP the creator
	rsvp := &model.RSVP{
		HangoutID: hangout.ID,
		UserID:    creatorID,
		Status:    model.RSVPStatusPending,
	}
	s.rsvpRepo.Create(rsvp)

	return hangout, nil
}

func (s *HangoutService) GetByID(id uuid.UUID) (*model.Hangout, error) {
	return s.hangoutRepo.FindByID(id)
}

func (s *HangoutService) GetByShareCode(code string) (*model.Hangout, error) {
	return s.hangoutRepo.FindByShareCode(code)
}

func (s *HangoutService) GetUserHangouts(userID uuid.UUID, limit, offset int) ([]model.Hangout, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.hangoutRepo.FindByUserID(userID, limit, offset)
}

func (s *HangoutService) GetUserParticipating(userID uuid.UUID, limit, offset int) ([]model.Hangout, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.hangoutRepo.FindUserParticipating(userID, limit, offset)
}

func (s *HangoutService) Update(id uuid.UUID, input CreateHangoutInput, userID uuid.UUID) (*model.Hangout, error) {
	hangout, err := s.hangoutRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if hangout.CreatedBy != userID {
		return nil, errors.New("not authorized to update this hangout")
	}

	if input.Title != "" {
		hangout.Title = input.Title
	}
	if input.Description != "" {
		hangout.Description = input.Description
	}
	if input.Location != "" {
		hangout.Location = input.Location
	}
	if input.PricePerPerson > 0 {
		hangout.PricePerPerson = input.PricePerPerson
	}
	if input.HangoutDate != "" {
		hangoutDate, err := time.Parse("2006-01-02", input.HangoutDate)
		if err == nil {
			hangout.HangoutDate = hangoutDate
		}
	}
	if input.HangoutTime != "" {
		hangout.HangoutTime = input.HangoutTime
	}
	if input.MaxPeople > 0 {
		hangout.MaxPeople = input.MaxPeople
	}

	if err := s.hangoutRepo.Update(hangout); err != nil {
		return nil, err
	}
	return hangout, nil
}

func (s *HangoutService) Delete(id uuid.UUID, userID uuid.UUID) error {
	hangout, err := s.hangoutRepo.FindByID(id)
	if err != nil {
		return err
	}

	if hangout.CreatedBy != userID {
		return errors.New("not authorized to delete this hangout")
	}

	return s.hangoutRepo.Delete(id)
}

func (s *HangoutService) GetShareURL(hangout *model.Hangout, baseURL string) string {
	return baseURL + "/join/" + hangout.ShareCode
}
