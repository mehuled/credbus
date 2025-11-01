package services

import (
	"database/sql"
	"fmt"
	"redbus/models"
	"redbus/utils"
)

type SearchService struct {
	db *sql.DB
}

func NewSearchService(db *sql.DB) *SearchService {
	return &SearchService{db: db}
}

func (s *SearchService) SearchRoutes(source, destination, dateStr string, page, limit int) ([]models.Route, int, error) {
	offset := utils.GetOffset(page, limit)
	
	var queryArgs []interface{}
	whereConditions := []string{"1=1"}

	// Date filter
	if dateStr != "" {
		parsedDate, err := utils.ParseDDMMYYYY(dateStr)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid date format: %v", err)
		}
		dateFilter := utils.FormatYYYYMMDD(parsedDate)
		whereConditions = append(whereConditions, "r.departure_date = ?")
		queryArgs = append(queryArgs, dateFilter)
	}

	// Source and destination matching logic (case-insensitive)
	if source != "" && destination != "" {
		// Check if source matches route source or any stop
		// Check if destination matches route destination or any stop
		// If both are stops, ensure source stop comes before destination stop
		whereConditions = append(whereConditions, `(
			(LOWER(r.source_city) = LOWER(?) AND LOWER(r.destination_city) = LOWER(?))
			OR (LOWER(r.source_city) = LOWER(?) AND EXISTS (
				SELECT 1 FROM stops s_dest WHERE s_dest.route_id = r.route_id AND LOWER(s_dest.city_name) = LOWER(?)
			))
			OR (EXISTS (
				SELECT 1 FROM stops s_source WHERE s_source.route_id = r.route_id AND LOWER(s_source.city_name) = LOWER(?)
			) AND LOWER(r.destination_city) = LOWER(?))
			OR (EXISTS (
				SELECT 1 FROM stops s_source WHERE s_source.route_id = r.route_id AND LOWER(s_source.city_name) = LOWER(?)
			) AND EXISTS (
				SELECT 1 FROM stops s_dest WHERE s_dest.route_id = r.route_id AND LOWER(s_dest.city_name) = LOWER(?)
				AND s_dest.stop_order > (
					SELECT stop_order FROM stops WHERE route_id = r.route_id AND LOWER(city_name) = LOWER(?)
				)
			))
		)`)
		queryArgs = append(queryArgs, source, destination, source, destination, source, destination, source, destination, source)
	} else if source != "" {
		whereConditions = append(whereConditions, `(LOWER(r.source_city) = LOWER(?) OR EXISTS (
			SELECT 1 FROM stops s WHERE s.route_id = r.route_id AND LOWER(s.city_name) = LOWER(?)
		))`)
		queryArgs = append(queryArgs, source, source)
	} else if destination != "" {
		whereConditions = append(whereConditions, `(LOWER(r.destination_city) = LOWER(?) OR EXISTS (
			SELECT 1 FROM stops s WHERE s.route_id = r.route_id AND LOWER(s.city_name) = LOWER(?)
		))`)
		queryArgs = append(queryArgs, destination, destination)
	}

	whereClause := ""
	for i, condition := range whereConditions {
		if i == 0 {
			whereClause = condition
		} else {
			whereClause += " AND " + condition
		}
	}

	// Build base query
	baseQuery := fmt.Sprintf(`
		SELECT DISTINCT r.route_id, r.bus_id, r.source_city, r.destination_city, 
			r.departure_date, r.departure_time, r.arrival_date, r.arrival_time,
			b.bus_name, b.total_seats, COALESCE(a.available, b.total_seats) as available_seats
		FROM routes r
		JOIN buses b ON r.bus_id = b.bus_id
		LEFT JOIN availability a ON r.route_id = a.route_id AND r.bus_id = a.bus_id
		WHERE %s`, whereClause)

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(DISTINCT r.route_id) FROM routes r WHERE %s", whereClause)
	var total int
	err := s.db.QueryRow(countQuery, queryArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	query := baseQuery + ` ORDER BY r.departure_date, r.departure_time LIMIT ? OFFSET ?`
	countArgs := make([]interface{}, len(queryArgs))
	copy(countArgs, queryArgs)
	queryArgs = append(queryArgs, limit, offset)

	rows, err := s.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var routes []models.Route
	for rows.Next() {
		var route models.Route
		err := rows.Scan(
			&route.RouteID, &route.BusID, &route.SourceCity, &route.DestinationCity,
			&route.DepartureDate, &route.DepartureTime, &route.ArrivalDate, &route.ArrivalTime,
			&route.BusName, &route.TotalSeats, &route.AvailableSeats,
		)
		if err != nil {
			return nil, 0, err
		}
		routes = append(routes, route)
	}

	return routes, total, rows.Err()
}
