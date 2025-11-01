package handlers

import (
	"encoding/json"
	"net/http"
	"redbus/models"
	"redbus/services"
)

func (h *Handler) Book(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.BookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.RouteID <= 0 {
		http.Error(w, "route_id is required", http.StatusBadRequest)
		return
	}

	if req.PassengerName == "" {
		http.Error(w, "passenger_name is required", http.StatusBadRequest)
		return
	}

	// Allocate seat
	bookingService := services.NewBookingService(h.getDB())
	booking, err := bookingService.AllocateSeat(req.RouteID, req.PassengerName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(booking)
}

func (h *Handler) ConfirmBooking(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.ConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.BookingID <= 0 {
		http.Error(w, "booking_id is required", http.StatusBadRequest)
		return
	}

	// Confirm booking
	bookingService := services.NewBookingService(h.getDB())
	booking, err := bookingService.ConfirmBooking(req.BookingID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(booking)
}
