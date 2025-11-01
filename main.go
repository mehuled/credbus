package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"redbus/database"
	"redbus/handlers"
)

func main() {
	// Initialize database
	dbPath := "redbus.db"
	if os.Getenv("DB_PATH") != "" {
		dbPath = os.Getenv("DB_PATH")
	}

	db, err := database.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Check and seed data if needed
	if err := database.CheckAndSeed(db); err != nil {
		log.Printf("Warning: Failed to seed data: %v", err)
	}

	// Initialize handlers
	handler := handlers.New(db)

	// Setup routes
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/routes", handler.GetRoutes).Methods("GET")
	api.HandleFunc("/search", handler.Search).Methods("GET")
	api.HandleFunc("/stops", handler.GetStops).Methods("GET")
	api.HandleFunc("/book", handler.Book).Methods("POST")
	api.HandleFunc("/book/confirm", handler.ConfirmBooking).Methods("POST")
	api.HandleFunc("/bookings", handler.GetBookings).Methods("GET")

	// Serve static files
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	// Start background job for cleaning expired bookings
	go startBookingCleanup(db, 30*time.Second)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func startBookingCleanup(db *database.DB, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run cleanup once immediately
	if err := database.CleanupExpiredBookings(db); err != nil {
		log.Printf("Error cleaning up expired bookings: %v", err)
	}

	for range ticker.C {
		if err := database.CleanupExpiredBookings(db); err != nil {
			log.Printf("Error cleaning up expired bookings: %v", err)
		}
	}
}
