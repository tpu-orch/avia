package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/tpu-orch/avia/internal/domain/models"
	"github.com/tpu-orch/avia/internal/domain/rules"
)

type TicketCommandRepo interface {
	GetTicketByID(ctx context.Context, ticketID int64) (*models.Ticket, error)
	UpdateTicketReservation(
		ctx context.Context,
		ticketID int64,
		status models.ReservationStatus,
		compositeBookingID *int64,
		expectedStatus models.ReservationStatus,
		expectedCompositeBookingID *int64,
	) error
}

var (
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrInvalidStatus           = errors.New("invalid reservation status")
	ErrFlightCancelled         = errors.New("flight is cancelled")
)

type TicketCommandService struct {
	repo TicketCommandRepo
}

func NewTicketCommandService(repo TicketCommandRepo) *TicketCommandService {
	return &TicketCommandService{repo: repo}
}

func (s *TicketCommandService) ReserveTicket(
	ctx context.Context,
	ticketID int64,
	compositeBookingID int64,
) (models.ReservationStatus, error) {
	return s.updateReservationStatus(ctx, ticketID, models.StatusReserved, compositeBookingID)
}

func (s *TicketCommandService) CancelTicket(
	ctx context.Context,
	ticketID int64,
	compositeBookingID int64,
) (models.ReservationStatus, error) {
	return s.updateReservationStatus(ctx, ticketID, models.StatusCancelled, compositeBookingID)
}

func (s *TicketCommandService) updateReservationStatus(
	ctx context.Context,
	ticketID int64,
	newStatus models.ReservationStatus,
	compositeBookingID int64,
) (models.ReservationStatus, error) {
	if ticketID < 1 || compositeBookingID < 1 {
		return "", fmt.Errorf("%w: ticket ID and composite booking ID must be positive", ErrInvalidParameter)
	}
	if !rules.IsValidStatus(newStatus) {
		return "", fmt.Errorf("%w: invalid target status %s", ErrInvalidStatus, newStatus)
	}

	ticket, err := s.repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", ErrTicketNotFound
		}
		return "", fmt.Errorf("repo get ticket by id: %w", err)
	}

	owned := ticket.CompositeBookingID != nil && *ticket.CompositeBookingID == compositeBookingID
	if ticket.ReservationStatus == newStatus && owned {
		return newStatus, nil
	}
	if newStatus == models.StatusReserved && ticket.Flight.IsCancelled {
		return "", ErrFlightCancelled
	}
	if !rules.IsValidTransition(ticket.ReservationStatus, newStatus) ||
		(newStatus == models.StatusReserved && !owned && (ticket.ReservationStatus != models.StatusAvailable || ticket.CompositeBookingID != nil)) ||
		(newStatus == models.StatusCancelled && !owned) {
		return "", fmt.Errorf(
			"%w: cannot transition from %s to %s for composite booking %d",
			ErrInvalidStatusTransition,
			ticket.ReservationStatus,
			newStatus,
			compositeBookingID,
		)
	}

	if err := s.repo.UpdateTicketReservation(ctx, ticketID, newStatus, &compositeBookingID, ticket.ReservationStatus, ticket.CompositeBookingID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", ErrTicketNotFound
		}
		if errors.Is(err, ErrInvalidStatusTransition) {
			current, readErr := s.repo.GetTicketByID(ctx, ticketID)
			if readErr != nil && !errors.Is(readErr, ErrNotFound) {
				return "", fmt.Errorf("reload ticket after concurrent update: %w", readErr)
			}
			if current != nil && current.ReservationStatus == newStatus &&
				current.CompositeBookingID != nil && *current.CompositeBookingID == compositeBookingID {
				return newStatus, nil
			}
		}
		return "", fmt.Errorf("repo update ticket reservation: %w", err)
	}

	return newStatus, nil
}
