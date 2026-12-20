-- +goose Up
CREATE TEMP TABLE january_demo_flights ON COMMIT DROP AS
SELECT origin.id AS from_id,
       destination.id AS to_id,
       (day::date + route.local_time) AT TIME ZONE route.timezone AS departure,
       route.duration,
       route.fare
FROM generate_series(DATE '2027-01-01', DATE '2027-01-31', INTERVAL '1 day') AS dates(day)
CROSS JOIN (
    VALUES
        ('LED', 'SVO', TIME '09:20', 'Europe/Moscow', INTERVAL '90 minutes', 5200, NULL::int),
        ('SVO', 'LED', TIME '18:40', 'Europe/Moscow', INTERVAL '95 minutes', 5400, NULL::int),
        ('LED', 'AER', TIME '07:45', 'Europe/Moscow', INTERVAL '225 minutes', 8400, 1),
        ('AER', 'LED', TIME '17:30', 'Europe/Moscow', INTERVAL '245 minutes', 8500, 5),
        ('SVO', 'KZN', TIME '10:55', 'Europe/Moscow', INTERVAL '90 minutes', 4100, 2),
        ('KZN', 'VKO', TIME '16:15', 'Europe/Moscow', INTERVAL '100 minutes', 4300, 4),
        ('LED', 'KGD', TIME '13:10', 'Europe/Moscow', INTERVAL '105 minutes', 4500, 6),
        ('OVB', 'SVX', TIME '11:40', 'Asia/Novosibirsk', INTERVAL '145 minutes', 6800, 7)
) AS route(origin, destination, local_time, timezone, duration, fare, weekday)
JOIN airports origin ON origin.code_iata = route.origin
JOIN airports destination ON destination.code_iata = route.destination
WHERE route.weekday IS NULL OR route.weekday = EXTRACT(ISODOW FROM day);

INSERT INTO flights (departure_date, arrival_date, from_airport_id, to_airport_id)
SELECT departure, departure + duration, from_id, to_id
FROM january_demo_flights demo
WHERE NOT EXISTS (
    SELECT 1 FROM flights f
    WHERE (f.from_airport_id, f.to_airport_id, f.departure_date) =
          (demo.from_id, demo.to_id, demo.departure)
);

INSERT INTO tickets (price, seat, flight_id)
SELECT demo.fare + seats.surcharge, seats.number, f.id
FROM january_demo_flights demo
JOIN flights f
    ON (f.from_airport_id, f.to_airport_id, f.departure_date, f.arrival_date) =
       (demo.from_id, demo.to_id, demo.departure, demo.departure + demo.duration)
CROSS JOIN (VALUES ('15A', 0), ('15B', 0), ('15C', 650)) AS seats(number, surcharge)
WHERE NOT EXISTS (
    SELECT 1 FROM tickets t WHERE t.flight_id = f.id AND t.seat = seats.number
);
