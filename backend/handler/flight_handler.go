package handler

import (
	"encoding/json"
	"flight-management/model"
	"flight-management/service"
	"log/slog"
	"net/http"
	"time"
)

type FlightHandler struct {
	flightService *service.FlightService
	logger        *slog.Logger
}

func NewFlightHandler(flightService *service.FlightService, logger *slog.Logger) *FlightHandler {
	return &FlightHandler{
		flightService: flightService,
		logger:        logger,
	}
}

// RegisterRoutes registers flight-related routes on the given mux.
func (h *FlightHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/flights", h.GetFlights)
	mux.HandleFunc("GET /api/flights/search", h.SearchFlights)
}

// GetFlights returns all flights with available seats > 0.
func (h *FlightHandler) GetFlights(w http.ResponseWriter, r *http.Request) {
	flights, err := h.flightService.GetAvailableFlights()
	if err != nil {
		h.logger.Error("GetFlights failed", "err", err)
		http.Error(w, `{"error":"failed to fetch flights"}`, http.StatusInternalServerError)
		return
	}

	if flights == nil {
		flights = []model.Flight{}
	}

	json.NewEncoder(w).Encode(flights)
}

// SearchFlights searches flights by destination and date.
// Query params: destination (required), date (required, format: YYYY-MM-DD)
func (h *FlightHandler) SearchFlights(w http.ResponseWriter, r *http.Request) {
	destination := r.URL.Query().Get("destination")
	dateStr := r.URL.Query().Get("date")

	if destination == "" || dateStr == "" {
		http.Error(w, `{"error":"destination and date query parameters are required"}`, http.StatusBadRequest)
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, `{"error":"invalid date format, use YYYY-MM-DD"}`, http.StatusBadRequest)
		return
	}

	flights, err := h.flightService.FindByDestinationAndTime(destination, date)
	if err != nil {
		h.logger.Error("SearchFlights failed", "err", err)
		http.Error(w, `{"error":"failed to search flights"}`, http.StatusInternalServerError)
		return
	}

	if flights == nil {
		flights = []model.Flight{}
	}

	json.NewEncoder(w).Encode(flights)
}
