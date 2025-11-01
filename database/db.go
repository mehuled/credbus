package database

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	*sql.DB
}

func InitDB(dbPath string) (*DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	if err := createTables(db); err != nil {
		return nil, err
	}

	log.Println("Database initialized successfully")
	return &DB{db}, nil
}

func createTables(db *sql.DB) error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS buses (
			bus_id INTEGER PRIMARY KEY AUTOINCREMENT,
			bus_name TEXT NOT NULL,
			total_seats INTEGER NOT NULL,
			created_at TEXT DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS routes (
			route_id INTEGER PRIMARY KEY AUTOINCREMENT,
			bus_id INTEGER NOT NULL,
			source_city TEXT NOT NULL,
			destination_city TEXT NOT NULL,
			departure_date TEXT NOT NULL,
			departure_time TEXT NOT NULL,
			arrival_date TEXT NOT NULL,
			arrival_time TEXT NOT NULL,
			FOREIGN KEY (bus_id) REFERENCES buses(bus_id)
		)`,
		`CREATE TABLE IF NOT EXISTS stops (
			stop_id INTEGER PRIMARY KEY AUTOINCREMENT,
			route_id INTEGER NOT NULL,
			city_name TEXT NOT NULL,
			stop_order INTEGER NOT NULL,
			arrival_time TEXT NOT NULL,
			distance_from_source REAL NOT NULL,
			FOREIGN KEY (route_id) REFERENCES routes(route_id)
		)`,
		`CREATE TABLE IF NOT EXISTS availability (
			route_id INTEGER NOT NULL,
			bus_id INTEGER NOT NULL,
			available INTEGER NOT NULL DEFAULT 0,
			committed INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (route_id, bus_id),
			FOREIGN KEY (route_id) REFERENCES routes(route_id),
			FOREIGN KEY (bus_id) REFERENCES buses(bus_id)
		)`,
		`CREATE TABLE IF NOT EXISTS bookings (
			booking_id INTEGER PRIMARY KEY AUTOINCREMENT,
			route_id INTEGER NOT NULL,
			bus_id INTEGER NOT NULL,
			seat_number INTEGER NOT NULL,
			passenger_name TEXT NOT NULL,
			booking_status TEXT NOT NULL DEFAULT 'pending',
			created_at TEXT DEFAULT CURRENT_TIMESTAMP,
			expires_at TEXT,
			confirmed_at TEXT,
			FOREIGN KEY (route_id) REFERENCES routes(route_id),
			FOREIGN KEY (bus_id) REFERENCES buses(bus_id),
			UNIQUE(route_id, seat_number)
		)`,
	}

	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}

	// Create index on bookings for faster queries
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_bookings_route ON bookings(route_id)`,
		`CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(booking_status, expires_at)`,
		`CREATE INDEX IF NOT EXISTS idx_routes_date ON routes(departure_date)`,
		`CREATE INDEX IF NOT EXISTS idx_stops_route ON stops(route_id)`,
	}

	for _, index := range indexes {
		if _, err := db.Exec(index); err != nil {
			log.Printf("Warning: Failed to create index: %v", err)
		}
	}

	return nil
}

func CleanupExpiredBookings(db *DB) error {
	// Get expired bookings before updating
	rows, err := db.Query(`
		SELECT route_id, bus_id FROM bookings 
		WHERE booking_status = 'pending' AND expires_at < datetime('now')
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var expiredRoutes []struct {
		RouteID int
		BusID   int
	}

	for rows.Next() {
		var routeID, busID int
		if err := rows.Scan(&routeID, &busID); err != nil {
			return err
		}
		expiredRoutes = append(expiredRoutes, struct {
			RouteID int
			BusID   int
		}{RouteID: routeID, BusID: busID})
	}

	if len(expiredRoutes) == 0 {
		return nil
	}

	// Update expired bookings
	query := `UPDATE bookings 
		SET booking_status = 'expired', expires_at = NULL 
		WHERE booking_status = 'pending' AND expires_at < datetime('now')`

	_, err = db.Exec(query)
	if err != nil {
		return err
	}

	log.Printf("Cleaned up %d expired bookings", len(expiredRoutes))

	// Update availability for expired bookings
	for _, route := range expiredRoutes {
		updateQuery := `UPDATE availability 
			SET committed = CASE WHEN committed > 0 THEN committed - 1 ELSE 0 END, available = available + 1
			WHERE route_id = ? AND bus_id = ?`
		if _, err := db.Exec(updateQuery, route.RouteID, route.BusID); err != nil {
			log.Printf("Error updating availability for expired booking (route %d, bus %d): %v", route.RouteID, route.BusID, err)
		}
	}

	return nil
}

