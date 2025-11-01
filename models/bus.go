package models

type Bus struct {
	BusID     int    `json:"bus_id" db:"bus_id"`
	BusName   string `json:"bus_name" db:"bus_name"`
	TotalSeats int   `json:"total_seats" db:"total_seats"`
	CreatedAt string `json:"created_at,omitempty" db:"created_at"`
}

