package kafka

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/tpu-orch/avia/internal/delivery/kafka/dto"
	service "github.com/tpu-orch/avia/internal/domain/services/avia"
)

type Handler struct {
	cmdService *service.TicketCommandService
	producer   *Producer
}

func NewHandler(cmdService *service.TicketCommandService, producer *Producer) *Handler {
	return &Handler{
		cmdService: cmdService,
		producer:   producer,
	}
}

func (h *Handler) ReserveTicket(ctx context.Context, ticketID int64, compositeBookingID int64) error {
	status, err := h.cmdService.ReserveTicket(ctx, ticketID, compositeBookingID)
	return h.sendResult(ctx, ticketID, compositeBookingID, "reserve", string(status), err)
}

func (h *Handler) CancelTicket(ctx context.Context, ticketID int64, compositeBookingID int64) error {
	status, err := h.cmdService.CancelTicket(ctx, ticketID, compositeBookingID)
	return h.sendResult(ctx, ticketID, compositeBookingID, "cancel", string(status), err)
}

func (h *Handler) sendResult(ctx context.Context, ticketID, compositeBookingID int64, operation, status string, err error) error {
	result := dto.ReservationStatusChangedPayload{
		CompositeBookingID: compositeBookingID,
		TicketID:           ticketID,
		Status:             status,
		Operation:          operation,
	}
	switch {
	case err == nil:
	case errors.Is(err, service.ErrTicketNotFound):
		result.Status, result.RejectionReason = "REJECTED", "Ticket not found"
	case errors.Is(err, service.ErrFlightCancelled):
		result.Status, result.RejectionReason = "REJECTED", "Flight is cancelled"
	case errors.Is(err, service.ErrInvalidStatusTransition):
		result.Status, result.RejectionReason = "REJECTED", "Ticket state or booking owner conflicts with command"
	default:
		return err
	}
	timer := time.NewTimer(time.Second + rand.N(2*time.Second+1))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}
	return h.producer.SendReservationStatusChanged(ctx, result)
}
