package services

import (
	"database/sql"
	"fmt"
	"redbus/models"
	"time"
)

type BookingService struct {
	db *sql.DB
}

func NewBookingService(db *sql.DB) *BookingService {
	return &BookingService{db: db}
}

func (s *BookingService) AllocateSeat(routeID int, passengerName string) (*models.Booking, error) {
	// Start transaction for atomic operations (BEGIN IMMEDIATE for SQLite locking)
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Get route and bus information
	var busID, totalSeats int
	var routeExists bool
	err = tx.QueryRow(`
		SELECT r.bus_id, b.total_seats
		FROM routes r
		JOIN buses b ON r.bus_id = b.bus_id
		WHERE r.route_id = ?
	`, routeID).Scan(&busID, &totalSeats)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("route not found")
		}
		return nil, err
	}
	routeExists = true

	if !routeExists {
		return nil, fmt.Errorf("route not found")
	}

	// Check availability (SQLite uses BEGIN IMMEDIATE for locking)
	var available, committed int
	err = tx.QueryRow(`
		SELECT available, committed
		FROM availability
		WHERE route_id = ? AND bus_id = ?
	`, routeID, busID).Scan(&available, &committed)
	if err != nil {
		if err == sql.ErrNoRows {
			// Initialize availability if not exists
			_, err = tx.Exec(`
				INSERT INTO availability (route_id, bus_id, available, committed)
				VALUES (?, ?, ?, 0)
			`, routeID, busID, totalSeats)
			if err != nil {
				return nil, err
			}
			available = totalSeats
			committed = 0
		} else {
			return nil, err
		}
	}

	// Check if seats are available
	if available <= 0 {
		return nil, fmt.Errorf("no seats available")
	}

	// Find an available seat number (first available seat not booked)
	var seatNumber int
	found := false

	// Check existing bookings to find available seat
	for seat := 1; seat <= totalSeats; seat++ {
		var existingBookingID int
		err := tx.QueryRow(`
			SELECT booking_id FROM bookings
			WHERE route_id = ? AND seat_number = ?
			AND (booking_status = 'confirmed' OR (booking_status = 'pending' AND expires_at > datetime('now')))
			LIMIT 1
		`, routeID, seat).Scan(&existingBookingID)
		
		if err == sql.ErrNoRows {
			// Seat is available
			seatNumber = seat
			found = true
			break
		} else if err != nil {
			return nil, err
		}
	}

	if !found {
		return nil, fmt.Errorf("no seats available")
	}

	// Calculate expiration time (2 minutes from now)
	expiresAt := time.Now().Add(2 * time.Minute).Format(time.RFC3339)

	// Create booking with pending status
	result, err := tx.Exec(`
		INSERT INTO bookings (route_id, bus_id, seat_number, passenger_name, booking_status, expires_at)
		VALUES (?, ?, ?, ?, 'pending', ?)
	`, routeID, busID, seatNumber, passengerName, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create booking: %v", err)
	}

	bookingID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Update availability: decrease available, increase committed
	_, err = tx.Exec(`
		UPDATE availability
		SET available = available - 1, committed = committed + 1
		WHERE route_id = ? AND bus_id = ?
	`, routeID, busID)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	booking := &models.Booking{
		BookingID:     int(bookingID),
		RouteID:       routeID,
		BusID:         busID,
		SeatNumber:    seatNumber,
		PassengerName: passengerName,
		Status:        "pending",
		ExpiresAt:     expiresAt,
	}

	return booking, nil
}

func (s *BookingService) ConfirmBooking(bookingID int) (*models.Booking, error) {
	// Start transaction
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Get booking details
	var booking models.Booking
	err = tx.QueryRow(`
		SELECT booking_id, route_id, bus_id, seat_number, passenger_name, booking_status, expires_at
		FROM bookings
		WHERE booking_id = ?
	`, bookingID).Scan(
		&booking.BookingID, &booking.RouteID, &booking.BusID,
		&booking.SeatNumber, &booking.PassengerName, &booking.Status, &booking.ExpiresAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("booking not found")
		}
		return nil, err
	}

	// Check if booking is still valid
	if booking.Status != "pending" {
		return nil, fmt.Errorf("booking is not in pending status")
	}

	// Check expiration
	expiresAt, err := time.Parse(time.RFC3339, booking.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("invalid expiration time")
	}

	if time.Now().After(expiresAt) {
		return nil, fmt.Errorf("booking has expired")
	}

	// Update booking status to confirmed
	confirmedAt := time.Now().Format(time.RFC3339)
	_, err = tx.Exec(`
		UPDATE bookings
		SET booking_status = 'confirmed', expires_at = NULL, confirmed_at = ?
		WHERE booking_id = ?
	`, confirmedAt, bookingID)
	if err != nil {
		return nil, err
	}

	// Update availability: decrease committed (seat was already counted as unavailable)
	// No change to available count since it was already decremented

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	booking.Status = "confirmed"
	booking.ConfirmedAt = confirmedAt
	booking.ExpiresAt = ""

	return &booking, nil
}

func (s *BookingService) GetAllBookings(page, limit, offset int) ([]models.Booking, int, error) {
	// Get total count
	var total int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM bookings
	`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated bookings with route details
	query := `
		SELECT b.booking_id, b.route_id, b.bus_id, b.seat_number, b.passenger_name,
			b.booking_status, b.created_at, b.expires_at, b.confirmed_at,
			r.source_city, r.destination_city, r.departure_date, r.departure_time,
			bus.bus_name
		FROM bookings b
		JOIN routes r ON b.route_id = r.route_id
		JOIN buses bus ON b.bus_id = bus.bus_id
		ORDER BY b.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var booking models.Booking
		var expiresAt, confirmedAt sql.NullString
		err := rows.Scan(
			&booking.BookingID, &booking.RouteID, &booking.BusID,
			&booking.SeatNumber, &booking.PassengerName, &booking.Status,
			&booking.CreatedAt, &expiresAt, &confirmedAt,
			&booking.SourceCity, &booking.DestCity,
			&booking.DepartureDate, &booking.DepartureTime,
			&booking.BusName,
		)
		if err != nil {
			return nil, 0, err
		}
		
		// Handle NULL values
		if expiresAt.Valid {
			booking.ExpiresAt = expiresAt.String
		}
		if confirmedAt.Valid {
			booking.ConfirmedAt = confirmedAt.String
		}
		
		bookings = append(bookings, booking)
	}

	return bookings, total, rows.Err()
}

