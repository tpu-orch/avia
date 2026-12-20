-- +goose Up
CREATE TABLE ticket_cancellations (
    composite_booking_id BIGINT PRIMARY KEY,
    ticket_id BIGINT NOT NULL REFERENCES tickets(id)
);

INSERT INTO ticket_cancellations (composite_booking_id, ticket_id)
SELECT composite_booking_id, id
FROM tickets
WHERE reservation_status = 'CANCELLED' AND composite_booking_id IS NOT NULL;

UPDATE tickets
SET reservation_status = 'AVAILABLE', composite_booking_id = NULL, updated_at = NOW()
WHERE reservation_status = 'CANCELLED' AND composite_booking_id IS NOT NULL;
