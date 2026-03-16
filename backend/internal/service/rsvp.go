package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"github.com/jessebett/tuende/internal/repository"
)

type RSVPService struct {
	rsvpRepo    *repository.RSVPRepository
	hangoutRepo *repository.HangoutRepository
}

func NewRSVPService(
	rsvpRepo *repository.RSVPRepository,
	hangoutRepo *repository.HangoutRepository,
) *RSVPService {
	return &RSVPService{
		rsvpRepo:    rsvpRepo,
		hangoutRepo: hangoutRepo,
	}
}

func (s *RSVPService) CreateRSVP(hangoutID, userID uuid.UUID) (*model.RSVP, error) {
	// Check if hangout exists
	hangout, err := s.hangoutRepo.FindByID(hangoutID)
	if err != nil {
		return nil, errors.New("hangout not found")
	}

	// Check if already RSVP'd
	exists, _ := s.rsvpRepo.Exists(hangoutID, userID)
	if exists {
		return nil, errors.New("already RSVP'd to this hangout")
	}

	// Check capacity
	if hangout.MaxPeople > 0 {
		paidCount, _ := s.hangoutRepo.GetRSVPCount(hangoutID, model.RSVPStatusPaid)
		if int(paidCount) >= hangout.MaxPeople {
			return nil, errors.New("hangout is full")
		}
	}

	rsvp := &model.RSVP{
		HangoutID: hangoutID,
		UserID:    userID,
		Status:    model.RSVPStatusPending,
	}

	if err := s.rsvpRepo.Create(rsvp); err != nil {
		return nil, err
	}

	return rsvp, nil
}

func (s *RSVPService) GetByID(id uuid.UUID) (*model.RSVP, error) {
	return s.rsvpRepo.FindByID(id)
}

func (s *RSVPService) GetByHangout(hangoutID uuid.UUID) ([]model.RSVP, error) {
	return s.rsvpRepo.FindByHangoutID(hangoutID)
}

func (s *RSVPService) GetUserRSVP(hangoutID, userID uuid.UUID) (*model.RSVP, error) {
	return s.rsvpRepo.FindByHangoutAndUser(hangoutID, userID)
}

func (s *RSVPService) MarkPaid(rsvpID, paymentID uuid.UUID) error {
	return s.rsvpRepo.LinkPayment(rsvpID, paymentID)
}

func (s *RSVPService) Cancel(rsvpID, userID uuid.UUID) error {
	rsvp, err := s.rsvpRepo.FindByID(rsvpID)
	if err != nil {
		return err
	}

	if rsvp.UserID != userID {
		return errors.New("not authorized to cancel this RSVP")
	}

	// If paid, would need refund logic here
	if rsvp.Status == model.RSVPStatusPaid {
		return errors.New("cannot cancel paid RSVP, contact support for refund")
	}

	return s.rsvpRepo.UpdateStatus(rsvpID, model.RSVPStatusCancelled)
}

func (s *RSVPService) GetHangoutAttendees(hangoutID uuid.UUID) ([]model.RSVP, error) {
	rsvps, err := s.rsvpRepo.FindByHangoutID(hangoutID)
	if err != nil {
		return nil, err
	}

	// Filter to only paid RSVPs
	var attendees []model.RSVP
	for _, rsvp := range rsvps {
		if rsvp.Status == model.RSVPStatusPaid {
			attendees = append(attendees, rsvp)
		}
	}
	return attendees, nil
}
