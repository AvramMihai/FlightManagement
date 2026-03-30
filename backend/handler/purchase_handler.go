package handler

import (
	"encoding/json"
	"flight-management/model"
	"flight-management/service"
	"log/slog"
	"net/http"
)

type PurchaseHandler struct {
	purchaseService *service.PurchaseService
	logger          *slog.Logger
}

func NewPurchaseHandler(purchaseService *service.PurchaseService, logger *slog.Logger) *PurchaseHandler {
	return &PurchaseHandler{
		purchaseService: purchaseService,
		logger:          logger,
	}
}

// RegisterRoutes registers purchase-related routes on the given mux.
func (h *PurchaseHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/purchases", h.CreatePurchase)
}

// PurchaseRequest is the JSON body for creating a purchase.
type PurchaseRequest struct {
	FlightID       int64  `json:"flightId"`
	CustomerName   string `json:"customerName"`
	TouristNames   string `json:"touristNames"`
	BillingAddress string `json:"billingAddress"`
	SeatsReserved  int    `json:"seatsReserved"`
}

// CreatePurchase handles ticket purchasing.
func (h *PurchaseHandler) CreatePurchase(w http.ResponseWriter, r *http.Request) {
	var req PurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.FlightID == 0 || req.CustomerName == "" || req.SeatsReserved <= 0 {
		http.Error(w, `{"error":"flightId, customerName, and seatsReserved (>0) are required"}`, http.StatusBadRequest)
		return
	}

	purchase := &model.Purchase{
		FlightID:       req.FlightID,
		CustomerName:   req.CustomerName,
		TouristNames:   req.TouristNames,
		BillingAddress: req.BillingAddress,
		SeatsReserved:  req.SeatsReserved,
	}

	if err := h.purchaseService.CreatePurchase(purchase); err != nil {
		h.logger.Error("CreatePurchase failed", "err", err)
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(purchase)
}
