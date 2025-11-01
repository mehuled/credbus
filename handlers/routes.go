package handlers

import (
	"encoding/json"
	"net/http"
	"redbus/services"
	"redbus/utils"
)

func (h *Handler) GetRoutes(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	source := r.URL.Query().Get("source")
	destination := r.URL.Query().Get("destination")
	date := r.URL.Query().Get("date")

	// Parse pagination
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	pagination := utils.ParsePaginationParams(pageStr, limitStr)

	// Search routes
	searchService := services.NewSearchService(h.getDB())
	routes, total, err := searchService.SearchRoutes(source, destination, date, pagination.Page, pagination.Limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Create paginated response
	response := utils.NewPaginatedResponse(routes, pagination.Page, pagination.Limit, total)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
