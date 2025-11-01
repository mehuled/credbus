package models

type Availability struct {
	RouteID   int `json:"route_id" db:"route_id"`
	BusID     int `json:"bus_id" db:"bus_id"`
	Available int `json:"available" db:"available"`
	Committed int `json:"committed" db:"committed"`
}

