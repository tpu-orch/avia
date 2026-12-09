-- +goose Up
CREATE UNIQUE INDEX uq_tickets_composite_booking_id ON tickets(composite_booking_id);

-- +goose Down
DROP INDEX uq_tickets_composite_booking_id;
