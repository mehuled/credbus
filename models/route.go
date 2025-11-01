package models

type Route struct {
	RouteID         int    `json:"route_id" db:"route_id"`
	BusID           int    `json:"bus_id" db:"bus_id"`
	SourceCity      string `json:"source_city" db:"source_city"`
	DestinationCity string `json:"destination_city" db:"destination_city"`
	DepartureDate   string `json:"departure_date" db:"departure_date"`
	DepartureTime   string `json:"departure_time" db:"departure_time"`
	ArrivalDate     string `json:"arrival_date" db:"arrival_date"`
	ArrivalTime     string `json:"arrival_time" db:"arrival_time"`
	BusName         string `json:"bus_name,omitempty"`
	TotalSeats      int    `json:"total_seats,omitempty"`
	AvailableSeats  int    `json:"available_seats,omitempty"`
}

