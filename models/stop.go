package models

type Stop struct {
	StopID            int    `json:"stop_id" db:"stop_id"`
	RouteID           int    `json:"route_id" db:"route_id"`
	CityName          string `json:"city_name" db:"city_name"`
	StopOrder         int    `json:"stop_order" db:"stop_order"`
	ArrivalTime       string `json:"arrival_time" db:"arrival_time"`
	DistanceFromSource float64 `json:"distance_from_source" db:"distance_from_source"`
}

