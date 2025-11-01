package database

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// Major Indian cities
var majorCities = []string{
	"Delhi", "Mumbai", "Bangalore", "Chennai", "Kolkata",
	"Hyderabad", "Pune", "Ahmedabad", "Jaipur", "Surat",
	"Lucknow", "Kanpur", "Nagpur", "Indore", "Thane",
	"Bhopal", "Visakhapatnam", "Patna", "Vadodara", "Ghaziabad",
}

// Smaller towns for intermediate stops
var smallerTowns = []string{
	"Vellore", "Salem", "Tirupati", "Coimbatore", "Madurai",
	"Tumkur", "Mysore", "Mangalore", "Hubli", "Belgaum",
	"Nashik", "Aurangabad", "Solapur", "Kolhapur", "Sangli",
	"Baramati", "Satara", "Ratnagiri", "Jalgaon", "Dhule",
	"Bharuch", "Anand", "Nadiad", "Mehsana", "Gandhinagar",
	"Alwar", "Bharatpur", "Kota", "Ajmer", "Bhilwara",
	"Jhansi", "Agra", "Mathura", "Aligarh", "Meerut",
	"Bareilly", "Moradabad", "Saharanpur", "Muzaffarnagar", "Dehradun",
	"Bilaspur", "Raipur", "Durg", "Bhilai", "Rajkot",
	"Jamnagar", "Porbandar", "Junagadh", "Bhavnagar", "Gandhidham",
}

var busNames = []string{
	"Volvo AC Sleeper", "Mercedes-Benz Multi-Axle", "Scania Premium",
	"Tata Starbus AC", "Ashok Leyland AC", "Eicher Skyline",
	"Volvo 9400 Multi-Axle", "Mercedes-Benz 371R", "Scania Metrolink",
	"Volvo B11R", "Tata LPO 1613", "Ashok Leyland Intercity",
	"Volvo 8400", "Mercedes-Benz 1626", "Scania Touring",
	"Volvo B7R", "Tata Ultramarc", "Ashok Leyland JanBus",
	"Volvo 9400XL", "Mercedes-Benz Tourismo",
}

func SeedData(db *DB) error {
	log.Println("Starting seed data generation...")

	// Clear existing data
	if err := clearExistingData(db); err != nil {
		return err
	}

	// Seed buses
	buses, err := seedBuses(db)
	if err != nil {
		return fmt.Errorf("failed to seed buses: %v", err)
	}
	log.Printf("Seeded %d buses", len(buses))

	// Seed routes with stops
	routes, err := seedRoutes(db, buses)
	if err != nil {
		return fmt.Errorf("failed to seed routes: %v", err)
	}
	log.Printf("Seeded %d routes", len(routes))

	// Seed Bangalore to Chennai routes for every day in November
	novemberRoutes, err := seedBangaloreChennaiRoutes(db, buses)
	if err != nil {
		return fmt.Errorf("failed to seed Bangalore-Chennai routes: %v", err)
	}
	log.Printf("Seeded %d Bangalore-Chennai routes for November", len(novemberRoutes))

	// Initialize availability for all routes
	if err := initializeAvailability(db); err != nil {
		return fmt.Errorf("failed to initialize availability: %v", err)
	}

	log.Println("Seed data generation completed successfully")
	return nil
}

func clearExistingData(db *DB) error {
	tables := []string{"bookings", "availability", "stops", "routes", "buses"}
	for _, table := range tables {
		if _, err := db.Exec(fmt.Sprintf("DELETE FROM %s", table)); err != nil {
			return err
		}
	}
	return nil
}

func seedBuses(db *DB) ([]int, error) {
	rand.Seed(time.Now().UnixNano())
	var busIDs []int

	for _, busName := range busNames {
		// Random seats between 35 and 50
		totalSeats := 35 + rand.Intn(16)

		result, err := db.Exec(
			"INSERT INTO buses (bus_name, total_seats) VALUES (?, ?)",
			busName, totalSeats,
		)
		if err != nil {
			return nil, err
		}

		busID, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		busIDs = append(busIDs, int(busID))
		log.Printf("Created bus %d: %s (%d seats)", int(busID), busName, totalSeats)
	}

	return busIDs, nil
}

func seedRoutes(db *DB, busIDs []int) ([]int, error) {
	rand.Seed(time.Now().UnixNano())
	var routeIDs []int

	// Create 20 routes between different city pairs
	usedPairs := make(map[string]bool)

	for i := 0; i < 20; i++ {
		// Select random source and destination
		source, dest := selectCityPair(usedPairs)
		usedPairs[fmt.Sprintf("%s-%s", source, dest)] = true
		usedPairs[fmt.Sprintf("%s-%s", dest, source)] = true // Avoid reverse routes

		// Get random bus
		busID := busIDs[rand.Intn(len(busIDs))]

		// Generate random dates in the next 30 days
		daysFromNow := rand.Intn(30)
		departureDate := time.Now().AddDate(0, 0, daysFromNow)
		arrivalDate := departureDate.AddDate(0, 0, 1) // Arrival next day

		// Random departure time between 6 AM and 11 PM
		departureHour := 6 + rand.Intn(18)
		departureTime := fmt.Sprintf("%02d:00", departureHour)

		// Arrival time next day morning
		arrivalHour := 6 + rand.Intn(6)
		arrivalTime := fmt.Sprintf("%02d:00", arrivalHour)

		departureDateStr := departureDate.Format("2006-01-02")
		arrivalDateStr := arrivalDate.Format("2006-01-02")

		result, err := db.Exec(`
			INSERT INTO routes (bus_id, source_city, destination_city, departure_date, departure_time, arrival_date, arrival_time)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, busID, source, dest, departureDateStr, departureTime, arrivalDateStr, arrivalTime)

		if err != nil {
			return nil, err
		}

		routeID, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}

		routeIDs = append(routeIDs, int(routeID))

		// Add intermediate stops (5-7 stops per route)
		numStops := 5 + rand.Intn(3) // 5 to 7 stops
		if err := seedStops(db, int(routeID), source, dest, numStops, departureDate, departureTime); err != nil {
			return nil, fmt.Errorf("failed to seed stops for route %d: %v", routeID, err)
		}

		log.Printf("Created route %d: %s -> %s (Bus %d, %d stops)", int(routeID), source, dest, busID, numStops)
	}

	return routeIDs, nil
}

func seedBangaloreChennaiRoutes(db *DB, busIDs []int) ([]int, error) {
	rand.Seed(time.Now().UnixNano())
	var routeIDs []int

	source := "Bangalore"
	dest := "Chennai"

	// Create routes for every day in November 2025
	year := 2025
	month := time.November
	daysInNovember := 30

	for day := 1; day <= daysInNovember; day++ {
		departureDate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		arrivalDate := departureDate.AddDate(0, 0, 1) // Arrival next day

		// Random departure time between 6 AM and 11 PM
		departureHour := 6 + rand.Intn(18)
		departureTime := fmt.Sprintf("%02d:00", departureHour)

		// Arrival time next day morning (between 6 AM and 12 PM)
		arrivalHour := 6 + rand.Intn(6)
		arrivalTime := fmt.Sprintf("%02d:00", arrivalHour)

		departureDateStr := departureDate.Format("2006-01-02")
		arrivalDateStr := arrivalDate.Format("2006-01-02")

		// Select random bus for each day
		busID := busIDs[rand.Intn(len(busIDs))]

		result, err := db.Exec(`
			INSERT INTO routes (bus_id, source_city, destination_city, departure_date, departure_time, arrival_date, arrival_time)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, busID, source, dest, departureDateStr, departureTime, arrivalDateStr, arrivalTime)

		if err != nil {
			return nil, err
		}

		routeID, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}

		routeIDs = append(routeIDs, int(routeID))

		// Add intermediate stops (5-7 stops per route)
		numStops := 5 + rand.Intn(3) // 5 to 7 stops
		if err := seedStops(db, int(routeID), source, dest, numStops, departureDate, departureTime); err != nil {
			return nil, fmt.Errorf("failed to seed stops for route %d: %v", routeID, err)
		}

		log.Printf("Created Bangalore-Chennai route %d for %s (Bus %d, %d stops)", int(routeID), departureDateStr, busID, numStops)
	}

	return routeIDs, nil
}

func selectCityPair(usedPairs map[string]bool) (string, string) {
	rand.Seed(time.Now().UnixNano())
	maxAttempts := 100

	for i := 0; i < maxAttempts; i++ {
		sourceIdx := rand.Intn(len(majorCities))
		destIdx := rand.Intn(len(majorCities))

		if sourceIdx == destIdx {
			continue
		}

		source := majorCities[sourceIdx]
		dest := majorCities[destIdx]

		pairKey := fmt.Sprintf("%s-%s", source, dest)
		if !usedPairs[pairKey] {
			return source, dest
		}
	}

	// Fallback: return first two cities if all pairs are used
	return majorCities[0], majorCities[1]
}

func seedStops(db *DB, routeID int, source, dest string, numStops int, departureDate time.Time, departureTime string) error {
	rand.Seed(time.Now().UnixNano())

	// Select intermediate towns
	selectedTowns := make(map[string]bool)
	for len(selectedTowns) < numStops {
		town := smallerTowns[rand.Intn(len(smallerTowns))]
		if town != source && town != dest {
			selectedTowns[town] = true
		}
	}

	towns := make([]string, 0, numStops)
	for town := range selectedTowns {
		towns = append(towns, town)
	}

	// Calculate time progression and distances
	depHour, _ := time.Parse("15:04", departureTime)
	baseTime := time.Date(departureDate.Year(), departureDate.Month(), departureDate.Day(), depHour.Hour(), 0, 0, 0, time.UTC)
	
	distanceStep := 150.0 / float64(numStops+1) // Total distance ~150km, divided by stops

	for i, town := range towns {
		stopOrder := i + 1
		// Each stop is approximately 2-3 hours after the previous one
		hoursAfterStart := (i + 1) * 3
		arrivalTime := baseTime.Add(time.Duration(hoursAfterStart) * time.Hour)
		arrivalTimeStr := arrivalTime.Format("15:04")
		
		distance := distanceStep * float64(stopOrder)

		_, err := db.Exec(`
			INSERT INTO stops (route_id, city_name, stop_order, arrival_time, distance_from_source)
			VALUES (?, ?, ?, ?, ?)
		`, routeID, town, stopOrder, arrivalTimeStr, distance)

		if err != nil {
			return err
		}
	}

	return nil
}

func initializeAvailability(db *DB) error {
	// Get all routes with their bus information
	rows, err := db.Query(`
		SELECT r.route_id, r.bus_id, b.total_seats
		FROM routes r
		JOIN buses b ON r.bus_id = b.bus_id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var routeID, busID, totalSeats int
		if err := rows.Scan(&routeID, &busID, &totalSeats); err != nil {
			return err
		}

		// Initialize with all seats available, none committed
		_, err := db.Exec(`
			INSERT INTO availability (route_id, bus_id, available, committed)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(route_id, bus_id) DO NOTHING
		`, routeID, busID, totalSeats, 0)

		if err != nil {
			return err
		}
	}

	return rows.Err()
}

func CheckAndSeed(db *DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM buses").Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if count == 0 {
		log.Println("No data found, seeding database...")
		return SeedData(db)
	}

	log.Printf("Database already contains %d buses, skipping seed", count)
	return nil
}

