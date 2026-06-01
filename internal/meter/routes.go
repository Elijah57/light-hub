package meter

import (
	"github.com/gorilla/mux"
)

// SetupMeterRoutes configures all meter-related routes
func SetupMeterRoutes(router *mux.Router, handler *MeterHandler) {
	// Create a subrouter for meter API
	api := router.PathPrefix("/api/v1").Subrouter()

	// Health check
	api.HandleFunc("/meters/health", handler.HealthCheckHandler).Methods("GET")

	// Meter Management Routes
	api.HandleFunc("/meters/register", handler.RegisterMeterHandler).Methods("POST")
	api.HandleFunc("/meters/generate-number", handler.GenerateMeterNumberHandler).Methods("GET")
	api.HandleFunc("/meters/validate", handler.ValidateMeterHandler).Methods("POST")
	api.HandleFunc("/meters/search", handler.SearchMetersHandler).Methods("GET")
	api.HandleFunc("/meters/{meter_number}", handler.GetMeterDetailsHandler).Methods("GET")
	api.HandleFunc("/meters/{meter_number}/balance", handler.GetMeterBalanceHandler).Methods("GET")
	api.HandleFunc("/meters/{meter_number}/status", handler.UpdateMeterStatusHandler).Methods("PUT")
	api.HandleFunc("/meters/{meter_number}/tariff", handler.UpdateMeterTariffHandler).Methods("PUT")
	api.HandleFunc("/meters/{meter_number}/statistics", handler.GetMeterStatisticsHandler).Methods("GET")

	// Purchase and Vending Routes
	api.HandleFunc("/meters/purchase", handler.PurchaseUnitsHandler).Methods("POST")
	api.HandleFunc("/meters/recharge", handler.RechargeWithTokenHandler).Methods("POST")

	// Transaction Routes
	api.HandleFunc("/meters/{meter_number}/transactions", handler.GetTransactionHistoryHandler).Methods("GET")
	api.HandleFunc("/transactions/{transaction_ref}", handler.GetTransactionByRefHandler).Methods("GET")
}

// RegisterRoutes is an alternative function to register routes with a base router
func RegisterRoutes(router *mux.Router, handler *MeterHandler) {
	SetupMeterRoutes(router, handler)
}
