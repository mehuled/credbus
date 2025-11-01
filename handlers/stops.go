package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"redbus/services"
)

func (h *Handler) GetStops(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get route_id from query parameter
	routeIDStr := r.URL.Query().Get("route_id")
	if routeIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "route_id is required"})
		return
	}

	routeID, err := strconv.Atoi(routeIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid route_id"})
		return
	}

	// Get stops
	stopService := services.NewStopService(h.getDB())
	stops, err := stopService.GetStopsByRouteID(routeID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"stops": stops})
}

