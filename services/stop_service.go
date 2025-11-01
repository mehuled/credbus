package services

import (
	"database/sql"
	"redbus/models"
)

type StopService struct {
	db *sql.DB
}

func NewStopService(db *sql.DB) *StopService {
	return &StopService{db: db}
}

func (s *StopService) GetStopsByRouteID(routeID int) ([]models.Stop, error) {
	query := `
		SELECT stop_id, route_id, city_name, stop_order, arrival_time, distance_from_source
		FROM stops
		WHERE route_id = ?
		ORDER BY stop_order ASC
	`

	rows, err := s.db.Query(query, routeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stops []models.Stop
	for rows.Next() {
		var stop models.Stop
		err := rows.Scan(
			&stop.StopID, &stop.RouteID, &stop.CityName,
			&stop.StopOrder, &stop.ArrivalTime, &stop.DistanceFromSource,
		)
		if err != nil {
			return nil, err
		}
		stops = append(stops, stop)
	}

	return stops, rows.Err()
}

