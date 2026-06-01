package meter

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// MeterHandler handles HTTP requests for meter operations
type MeterHandler struct {
	service MeterService
}

// NewMeterHandler creates a new meter handler
func NewMeterHandler(service MeterService) *MeterHandler {
	return &MeterHandler{
		service: service,
	}
}

// RegisterMeterHandler handles meter registration
// POST /api/v1/meters/register
func (h *MeterHandler) RegisterMeterHandler(w http.ResponseWriter, r *http.Request) {
	var req RegisterMeterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	// Validate request
	if err := validateRegisterMeterRequest(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	meter, err := h.service.RegisterMeter(r.Context(), &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to register meter", err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, SuccessResponse{
		Success: true,
		Message: "Meter registered successfully",
		Data:    meter,
	})
}

// GetMeterDetailsHandler retrieves meter details
// GET /api/v1/meters/{meter_number}
func (h *MeterHandler) GetMeterDetailsHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	meterNumber := vars["meter_number"]

	if meterNumber == "" {
		respondWithError(w, http.StatusBadRequest, "Meter number is required", "")
		return
	}

	meter, err := h.service.GetMeterDetails(r.Context(), meterNumber)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Meter not found", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Meter details retrieved successfully",
		Data:    meter,
	})
}

// GetMeterBalanceHandler retrieves meter balance
// GET /api/v1/meters/{meter_number}/balance
func (h *MeterHandler) GetMeterBalanceHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	meterNumber := vars["meter_number"]

	if meterNumber == "" {
		respondWithError(w, http.StatusBadRequest, "Meter number is required", "")
		return
	}

	balance, err := h.service.GetMeterBalance(r.Context(), meterNumber)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Meter not found", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Balance retrieved successfully",
		Data:    balance,
	})
}

// ValidateMeterHandler validates a meter number
// POST /api/v1/meters/validate
func (h *MeterHandler) ValidateMeterHandler(w http.ResponseWriter, r *http.Request) {
	var req ValidateMeterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	if req.MeterNumber == "" {
		respondWithError(w, http.StatusBadRequest, "Meter number is required", "")
		return
	}

	validation, err := h.service.ValidateMeter(r.Context(), req.MeterNumber)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Validation failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: validation.IsValid,
		Message: validation.Message,
		Data:    validation,
	})
}

// UpdateMeterStatusHandler updates meter status
// PUT /api/v1/meters/{meter_number}/status
func (h *MeterHandler) UpdateMeterStatusHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	meterNumber := vars["meter_number"]

	var req UpdateMeterStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	req.MeterNumber = meterNumber

	if err := h.service.UpdateMeterStatus(r.Context(), &req); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update meter status", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Meter status updated successfully",
	})
}

// UpdateMeterTariffHandler updates meter tariff
// PUT /api/v1/meters/{meter_number}/tariff
func (h *MeterHandler) UpdateMeterTariffHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	meterNumber := vars["meter_number"]

	var req UpdateTariffRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	req.MeterNumber = meterNumber

	if err := h.service.UpdateMeterTariff(r.Context(), &req); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update tariff", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Tariff updated successfully",
	})
}

// SearchMetersHandler searches for meters
// GET /api/v1/meters/search?q=query&limit=20&offset=0
func (h *MeterHandler) SearchMetersHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		respondWithError(w, http.StatusBadRequest, "Search query is required", "")
		return
	}

	limit := getIntQueryParam(r, "limit", 20)
	offset := getIntQueryParam(r, "offset", 0)

	meters, err := h.service.SearchMeters(r.Context(), query, limit, offset)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Search failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Search completed successfully",
		Data:    meters,
	})
}

// PurchaseUnitsHandler handles electricity unit purchase
// POST /api/v1/meters/purchase
func (h *MeterHandler) PurchaseUnitsHandler(w http.ResponseWriter, r *http.Request) {
	var req PurchaseUnitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	// Validate request
	if err := validatePurchaseUnitsRequest(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	purchase, err := h.service.PurchaseUnits(r.Context(), &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Purchase failed", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Units purchased successfully",
		Data:    purchase,
	})
}

// RechargeWithTokenHandler applies a token to a meter
// POST /api/v1/meters/recharge
func (h *MeterHandler) RechargeWithTokenHandler(w http.ResponseWriter, r *http.Request) {
	var req RechargeTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	if req.MeterNumber == "" || req.Token == "" {
		respondWithError(w, http.StatusBadRequest, "Meter number and token are required", "")
		return
	}

	recharge, err := h.service.RechargeWithToken(r.Context(), &req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to apply token", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Token applied successfully",
		Data:    recharge,
	})
}

// GetTransactionHistoryHandler retrieves transaction history
// GET /api/v1/meters/{meter_number}/transactions
func (h *MeterHandler) GetTransactionHistoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	meterNumber := vars["meter_number"]

	if meterNumber == "" {
		respondWithError(w, http.StatusBadRequest, "Meter number is required", "")
		return
	}

	req := TransactionHistoryRequest{
		MeterNumber: meterNumber,
		Limit:       getIntQueryParam(r, "limit", 20),
		Offset:      getIntQueryParam(r, "offset", 0),
	}

	// Parse date range if provided
	if startDateStr := r.URL.Query().Get("start_date"); startDateStr != "" {
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			req.StartDate = &startDate
		}
	}

	if endDateStr := r.URL.Query().Get("end_date"); endDateStr != "" {
		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			req.EndDate = &endDate
		}
	}

	if status := r.URL.Query().Get("status"); status != "" {
		req.Status = status
	}

	history, err := h.service.GetTransactionHistory(r.Context(), &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve transactions", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Transaction history retrieved successfully",
		Data:    history,
	})
}

// GetTransactionByRefHandler retrieves a single transaction
// GET /api/v1/transactions/{transaction_ref}
func (h *MeterHandler) GetTransactionByRefHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	transactionRef := vars["transaction_ref"]

	if transactionRef == "" {
		respondWithError(w, http.StatusBadRequest, "Transaction reference is required", "")
		return
	}

	transaction, err := h.service.GetTransactionByRef(r.Context(), transactionRef)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Transaction not found", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Transaction retrieved successfully",
		Data:    transaction,
	})
}

// GetMeterStatisticsHandler retrieves meter statistics
// GET /api/v1/meters/{meter_number}/statistics
func (h *MeterHandler) GetMeterStatisticsHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	meterNumber := vars["meter_number"]

	if meterNumber == "" {
		respondWithError(w, http.StatusBadRequest, "Meter number is required", "")
		return
	}

	stats, err := h.service.GetMeterStatistics(r.Context(), meterNumber)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve statistics", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Statistics retrieved successfully",
		Data:    stats,
	})
}

// GenerateMeterNumberHandler generates a new meter number
// GET /api/v1/meters/generate-number
func (h *MeterHandler) GenerateMeterNumberHandler(w http.ResponseWriter, r *http.Request) {
	meterNumber := h.service.GenerateMeterNumber()

	respondWithJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Meter number generated successfully",
		Data: map[string]string{
			"meter_number": meterNumber,
		},
	})
}

// HealthCheckHandler checks if the service is running
// GET /api/v1/meters/health
func (h *MeterHandler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"service":   "meter-service",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// Helper Functions

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal server error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// respondWithError sends an error response
func respondWithError(w http.ResponseWriter, code int, message string, details string) {
	respondWithJSON(w, code, ErrorResponse{
		Error:   message,
		Message: details,
	})
}

// getIntQueryParam extracts an integer query parameter with a default value
func getIntQueryParam(r *http.Request, param string, defaultValue int) int {
	valueStr := r.URL.Query().Get(param)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

// Validation Functions

// validateRegisterMeterRequest validates the register meter request
func validateRegisterMeterRequest(req *RegisterMeterRequest) error {
	if req.MeterNumber == "" {
		return errMissingField("meter_number")
	}
	if req.AccountNumber == "" {
		return errMissingField("account_number")
	}
	if req.CustomerName == "" {
		return errMissingField("customer_name")
	}
	if req.CustomerPhone == "" {
		return errMissingField("customer_phone")
	}
	if req.MeterType == "" {
		return errMissingField("meter_type")
	}
	if req.TariffClass == "" {
		return errMissingField("tariff_class")
	}
	if req.Address == "" {
		return errMissingField("address")
	}
	if req.State == "" {
		return errMissingField("state")
	}
	if req.LGA == "" {
		return errMissingField("lga")
	}
	if req.DiscoCode == "" {
		return errMissingField("disco_code")
	}
	if req.TariffRate <= 0 {
		return errInvalidField("tariff_rate", "must be greater than 0")
	}
	return nil
}

// validatePurchaseUnitsRequest validates the purchase units request
func validatePurchaseUnitsRequest(req *PurchaseUnitsRequest) error {
	if req.MeterNumber == "" {
		return errMissingField("meter_number")
	}
	if req.Amount <= 0 {
		return errInvalidField("amount", "must be greater than 0")
	}
	if req.PaymentMethod == "" {
		return errMissingField("payment_method")
	}
	return nil
}

// errMissingField returns an error for a missing required field
func errMissingField(field string) error {
	return &ValidationError{Field: field, Message: "field is required"}
}

// errInvalidField returns an error for an invalid field
func errInvalidField(field string, message string) error {
	return &ValidationError{Field: field, Message: message}
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
