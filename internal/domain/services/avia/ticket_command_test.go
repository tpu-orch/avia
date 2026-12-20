package service

import (
	"context"
	"errors"
	"testing"

	"github.com/tpu-orch/avia/internal/domain/models"
)

var ErrRepo = errors.New("database connection lost")

type mockCommandRepo struct {
	getTicketFn         func(ctx context.Context, ticketID int64) (*models.Ticket, error)
	updateReservationFn func(ctx context.Context, ticketID int64, status models.ReservationStatus, compositeBookingID *int64, expectedStatus models.ReservationStatus, expectedCompositeBookingID *int64) error
	wasCancelled        bool
}

func (m *mockCommandRepo) WasTicketCancelled(context.Context, int64, int64) (bool, error) {
	return m.wasCancelled, nil
}

func (m *mockCommandRepo) GetTicketByID(ctx context.Context, ticketID int64) (*models.Ticket, error) {
	if m.getTicketFn != nil {
		return m.getTicketFn(ctx, ticketID)
	}
	return nil, ErrNotFound
}

func (m *mockCommandRepo) UpdateTicketReservation(ctx context.Context, ticketID int64, status models.ReservationStatus, compositeBookingID *int64, expectedStatus models.ReservationStatus, expectedCompositeBookingID *int64) error {
	if m.updateReservationFn != nil {
		return m.updateReservationFn(ctx, ticketID, status, compositeBookingID, expectedStatus, expectedCompositeBookingID)
	}
	return nil
}

func TestTicketCommandService_ReserveTicket(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		ticketID           int64
		compositeBookingID int64
		mockRepo           *mockCommandRepo
		want               models.ReservationStatus
		wantErr            error
	}{
		{
			name:               "success",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return &models.Ticket{
						ID:                1,
						ReservationStatus: models.StatusAvailable,
					}, nil
				},
				updateReservationFn: func(ctx context.Context, ticketID int64, status models.ReservationStatus, compositeBookingID *int64, expectedStatus models.ReservationStatus, expectedCompositeBookingID *int64) error {
					return nil
				},
			},
			want:    models.StatusReserved,
			wantErr: nil,
		},
		{
			name:               "cancelled flight",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(context.Context, int64) (*models.Ticket, error) {
					return &models.Ticket{
						ReservationStatus: models.StatusAvailable,
						Flight:            models.Flight{IsCancelled: true},
					}, nil
				},
				updateReservationFn: func(context.Context, int64, models.ReservationStatus, *int64, models.ReservationStatus, *int64) error {
					return ErrRepo
				},
			},
			wantErr: ErrFlightCancelled,
		},
		{
			name:               "invalid ticket ID",
			ticketID:           0,
			compositeBookingID: 100,
			mockRepo:           &mockCommandRepo{},
			want:               "",
			wantErr:            ErrInvalidParameter,
		},
		{
			name:               "ticket not found",
			ticketID:           999,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return nil, ErrNotFound
				},
			},
			want:    "",
			wantErr: ErrTicketNotFound,
		},
		{
			name:               "invalid transition",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return &models.Ticket{
						ID:                1,
						ReservationStatus: models.StatusReserved,
					}, nil
				},
			},
			want:    "",
			wantErr: ErrInvalidStatusTransition,
		},
		{
			name:               "database get ticket error",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return nil, ErrRepo
				},
			},
			want:    "",
			wantErr: ErrRepo,
		},
		{
			name:               "database update reservation status error",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return &models.Ticket{
						ID:                1,
						ReservationStatus: models.StatusAvailable,
					}, nil
				},
				updateReservationFn: func(ctx context.Context, ticketID int64, status models.ReservationStatus, compositeBookingID *int64, expectedStatus models.ReservationStatus, expectedCompositeBookingID *int64) error {
					return ErrRepo
				},
			},
			want:    "",
			wantErr: ErrRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := NewTicketCommandService(tt.mockRepo)
			got, err := s.ReserveTicket(context.Background(), tt.ticketID, tt.compositeBookingID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReserveTicket() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("ReserveTicket() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTicketCommandService_CancelTicket(t *testing.T) {
	t.Parallel()
	bookingID := int64(100)

	tests := []struct {
		name               string
		ticketID           int64
		compositeBookingID int64
		mockRepo           *mockCommandRepo
		want               models.ReservationStatus
		wantErr            error
	}{
		{
			name:               "success from reserved",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return &models.Ticket{
						ID:                 1,
						ReservationStatus:  models.StatusReserved,
						CompositeBookingID: &bookingID,
					}, nil
				},
				updateReservationFn: func(ctx context.Context, ticketID int64, status models.ReservationStatus, compositeBookingID *int64, expectedStatus models.ReservationStatus, expectedCompositeBookingID *int64) error {
					return nil
				},
			},
			want:    models.StatusCancelled,
			wantErr: nil,
		},
		{
			name:               "invalid ticket ID",
			ticketID:           -1,
			compositeBookingID: 100,
			mockRepo:           &mockCommandRepo{},
			want:               "",
			wantErr:            ErrInvalidParameter,
		},
		{
			name:               "database get ticket error",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return nil, ErrRepo
				},
			},
			want:    "",
			wantErr: ErrRepo,
		},
		{
			name:               "ticket not found",
			ticketID:           999,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return nil, ErrNotFound
				},
			},
			want:    "",
			wantErr: ErrTicketNotFound,
		},
		{
			name:               "invalid transition",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return &models.Ticket{
						ID:                1,
						ReservationStatus: models.StatusReserved,
					}, nil
				},
			},
			want:    "",
			wantErr: ErrInvalidStatusTransition,
		},
		{
			name:               "database update reservation status error",
			ticketID:           1,
			compositeBookingID: 100,
			mockRepo: &mockCommandRepo{
				getTicketFn: func(ctx context.Context, ticketID int64) (*models.Ticket, error) {
					return &models.Ticket{
						ID:                 1,
						ReservationStatus:  models.StatusReserved,
						CompositeBookingID: &bookingID,
					}, nil
				},
				updateReservationFn: func(ctx context.Context, ticketID int64, status models.ReservationStatus, compositeBookingID *int64, expectedStatus models.ReservationStatus, expectedCompositeBookingID *int64) error {
					return ErrRepo
				},
			},
			want:    "",
			wantErr: ErrRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := NewTicketCommandService(tt.mockRepo)
			got, err := s.CancelTicket(context.Background(), tt.ticketID, tt.compositeBookingID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CancelTicket() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("CancelTicket() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTicketCommandService_RetryAndOwnership(t *testing.T) {
	bookingID, otherBookingID := int64(100), int64(200)
	for _, tt := range []struct {
		name    string
		status  models.ReservationStatus
		owner   *int64
		cancel  bool
		history bool
		want    models.ReservationStatus
		wantErr error
	}{
		{"reserve retry", models.StatusReserved, &bookingID, false, false, models.StatusReserved, nil},
		{"cancel retry", models.StatusCancelled, &bookingID, true, false, models.StatusCancelled, nil},
		{"cancel retry after resale", models.StatusReserved, &otherBookingID, true, true, models.StatusCancelled, nil},
		{"cancel another booking", models.StatusReserved, &otherBookingID, true, false, "", ErrInvalidStatusTransition},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockCommandRepo{
				wasCancelled: tt.history,
				getTicketFn: func(context.Context, int64) (*models.Ticket, error) {
					return &models.Ticket{ReservationStatus: tt.status, CompositeBookingID: tt.owner}, nil
				},
				updateReservationFn: func(context.Context, int64, models.ReservationStatus, *int64, models.ReservationStatus, *int64) error {
					t.Fatal("retry or foreign booking must not update the ticket")
					return nil
				},
			}
			service := NewTicketCommandService(repo)
			var got models.ReservationStatus
			var err error
			if tt.cancel {
				got, err = service.CancelTicket(context.Background(), 1, bookingID)
			} else {
				got, err = service.ReserveTicket(context.Background(), 1, bookingID)
			}
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("got status %q, error %v; want status %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
