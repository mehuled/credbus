package models

type Booking struct {
	BookingID     int    `json:"booking_id" db:"booking_id"`
	RouteID       int    `json:"route_id" db:"route_id"`
	BusID         int    `json:"bus_id" db:"bus_id"`
	SeatNumber    int    `json:"seat_number" db:"seat_number"`
	PassengerName string `json:"passenger_name" db:"passenger_name"`
	Status        string `json:"booking_status" db:"booking_status"`
	CreatedAt     string `json:"created_at" db:"created_at"`
	ExpiresAt     string `json:"expires_at,omitempty" db:"expires_at"`
	ConfirmedAt   string `json:"confirmed_at,omitempty" db:"confirmed_at"`
	SourceCity    string `json:"source_city,omitempty"`
	DestCity      string `json:"destination_city,omitempty"`
	DepartureDate string `json:"departure_date,omitempty"`
	DepartureTime string `json:"departure_time,omitempty"`
	BusName       string `json:"bus_name,omitempty"`
}

type BookRequest struct {
	RouteID       int    `json:"route_id"`
	PassengerName string `json:"passenger_name"`
}

type ConfirmRequest struct {
	BookingID int `json:"booking_id"`
}

