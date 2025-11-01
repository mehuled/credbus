package handlers

import (
	"encoding/json"
	"net/http"
	"redbus/services"
	"redbus/utils"
)

func (h *Handler) GetBookings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse pagination
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	pagination := utils.ParsePaginationParams(pageStr, limitStr)
	offset := utils.GetOffset(pagination.Page, pagination.Limit)

	// Get bookings
	bookingService := services.NewBookingService(h.getDB())
	bookings, total, err := bookingService.GetAllBookings(pagination.Page, pagination.Limit, offset)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Create paginated response
	response := utils.NewPaginatedResponse(bookings, pagination.Page, pagination.Limit, total)
	json.NewEncoder(w).Encode(response)
}
