package handlers

import (
	"encoding/json"
	"net/http"
	"redbus/services"
	"redbus/utils"
)

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters (required)
	source := r.URL.Query().Get("source")
	destination := r.URL.Query().Get("destination")
	date := r.URL.Query().Get("date")

	if source == "" || destination == "" || date == "" {
		http.Error(w, "source, destination, and date are required parameters", http.StatusBadRequest)
		return
	}

	// Parse pagination
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	pagination := utils.ParsePaginationParams(pageStr, limitStr)

	// Search routes
	searchService := services.NewSearchService(h.getDB())
	routes, total, err := searchService.SearchRoutes(source, destination, date, pagination.Page, pagination.Limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Create paginated response
	response := utils.NewPaginatedResponse(routes, pagination.Page, pagination.Limit, total)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
