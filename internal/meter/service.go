package meter

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/Elijah57/light-hub/internal/apperrs"
	"github.com/Elijah57/light-hub/internal/models"
	"github.com/Elijah57/light-hub/internal/utils"
)

// MeterService defines the interface for meter business logic
type MeterService interface {
	// Meter Operations
	RegisterMeter(ctx context.Context, req *RegisterMeterRequest) (*MeterDetailsResponse, error)
	GetMeterDetails(ctx context.Context, meterNumber string) (*MeterDetailsResponse, error)
	GetMeterBalance(ctx context.Context, meterNumber string) (*MeterBalanceResponse, error)
	ValidateMeter(ctx context.Context, meterNumber string) (*ValidateMeterResponse, error)
	UpdateMeterStatus(ctx context.Context, req *UpdateMeterStatusRequest) error
	UpdateMeterTariff(ctx context.Context, req *UpdateTariffRequest) error
	SearchMeters(ctx context.Context, query string, limit, offset int) ([]MeterDetailsResponse, error)

	// Purchase/Vending Operations
	PurchaseUnits(ctx context.Context, req *PurchaseUnitsRequest) (*PurchaseUnitsResponse, error)
	RechargeWithToken(ctx context.Context, req *RechargeTokenRequest) (*RechargeTokenResponse, error)
	GenerateToken(ctx context.Context, meterNumber string, units float64, tid int64) (string, error)

	// Transaction Operations
	GetTransactionHistory(ctx context.Context, req *TransactionHistoryRequest) (*TransactionHistoryResponse, error)
	GetTransactionByRef(ctx context.Context, transactionRef string) (*TransactionResponse, error)
	GetMeterStatistics(ctx context.Context, meterNumber string) (*MeterStatisticsResponse, error)

	// Utility
	GenerateMeterNumber() string
	GenerateTransactionRef() string
}

// MeterServ implements the MeterService interface
type MeterServ struct {
	repo MeterRepository
}

// NewMeterService creates a new meter service
func NewMeterService(repo MeterRepository) MeterService {
	return &MeterServ{
		repo: repo,
	}
}

// RegisterMeter registers a new electricity meter
func (s *MeterServ) RegisterMeter(ctx context.Context, req *RegisterMeterRequest) (*MeterDetailsResponse, error) {
	// Check if meter already exists
	exists, _, err := s.repo.MeterExists(ctx, req.MeterNumber)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("meter already exists")
	}

	now := time.Now()
	meter := &models.Meter{
		MeterNumber:   req.MeterNumber,
		AccountNumber: req.AccountNumber,
		CustomerName:  req.CustomerName,
		CustomerPhone: req.CustomerPhone,
		CustomerEmail: req.CustomerEmail,
		MeterType:     models.MeterType(req.MeterType),
		Status:        models.MeterStatusActive,
		TariffClass:   models.TariffClass(req.TariffClass),
		Address:       req.Address,
		State:         req.State,
		LGA:           req.LGA,
		DiscoCode:     req.DiscoCode,
		TariffRate:    req.TariffRate,
		VATPercent:    7.5, // Nigerian VAT rate
		ActivatedAt:   &now,
		TIDCounter:    0,
	}

	if err := s.repo.AddNewMeter(ctx, meter); err != nil {
		return nil, err
	}

	return s.GetMeterDetails(ctx, meter.MeterNumber)
}

// GetMeterDetails retrieves detailed information about a meter
func (s *MeterServ) GetMeterDetails(ctx context.Context, meterNumber string) (*MeterDetailsResponse, error) {
	meter, err := s.repo.FetchMeterByNumber(ctx, meterNumber)
	if err != nil {
		return nil, err
	}

	return &MeterDetailsResponse{
		MeterNumber:         meter.MeterNumber,
		AccountNumber:       meter.AccountNumber,
		CustomerName:        meter.CustomerName,
		CustomerPhone:       meter.CustomerPhone,
		CustomerEmail:       meter.CustomerEmail,
		MeterType:           string(meter.MeterType),
		Status:              string(meter.Status),
		TariffClass:         string(meter.TariffClass),
		Address:             meter.Address,
		State:               meter.State,
		LGA:                 meter.LGA,
		DiscoCode:           meter.DiscoCode,
		CurrentBalance:      meter.CurrentBalance,
		TotalUnitsPurchased: meter.TotalUnitsPurchased,
		TotalAmountSpent:    meter.TotalAmountSpent,
		DebtAmount:          meter.DebtAmount,
		TariffRate:          meter.TariffRate,
		VATPercent:          meter.VATPercent,
		LastVendDate:        meter.LastVendDate,
		ActivatedAt:         meter.ActivatedAt,
		InstallationDate:    meter.InstallationDate,
		CreatedAt:           meter.CreatedAt,
		UpdatedAt:           meter.UpdatedAt,
	}, nil
}

// GetMeterBalance retrieves the current balance of a meter
func (s *MeterServ) GetMeterBalance(ctx context.Context, meterNumber string) (*MeterBalanceResponse, error) {
	meter, err := s.repo.FetchMeterByNumber(ctx, meterNumber)
	if err != nil {
		return nil, err
	}

	return &MeterBalanceResponse{
		MeterNumber:    meter.MeterNumber,
		CustomerName:   meter.CustomerName,
		AccountNumber:  meter.AccountNumber,
		CurrentBalance: meter.CurrentBalance,
		DebtAmount:     meter.DebtAmount,
		Status:         string(meter.Status),
		TariffRate:     meter.TariffRate,
		LastVendDate:   meter.LastVendDate,
	}, nil
}

// ValidateMeter validates a meter and returns basic information
func (s *MeterServ) ValidateMeter(ctx context.Context, meterNumber string) (*ValidateMeterResponse, error) {
	exists, meter, err := s.repo.MeterExists(ctx, meterNumber)
	if err != nil {
		return nil, err
	}

	if !exists || meter == nil {
		return &ValidateMeterResponse{
			MeterNumber: meterNumber,
			IsValid:     false,
			Message:     "Meter not found",
		}, nil
	}

	return &ValidateMeterResponse{
		MeterNumber:   meter.MeterNumber,
		AccountNumber: meter.AccountNumber,
		CustomerName:  meter.CustomerName,
		Address:       meter.Address,
		MeterType:     string(meter.MeterType),
		TariffClass:   string(meter.TariffClass),
		Status:        string(meter.Status),
		DiscoCode:     meter.DiscoCode,
		IsValid:       true,
		Message:       "Meter is valid",
	}, nil
}

// UpdateMeterStatus updates the status of a meter
func (s *MeterServ) UpdateMeterStatus(ctx context.Context, req *UpdateMeterStatusRequest) error {
	exists, _, err := s.repo.MeterExists(ctx, req.MeterNumber)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("meter not found")
	}

	status := models.MeterStatus(req.Status)
	return s.repo.UpdateMeterStatus(ctx, req.MeterNumber, status)
}

// UpdateMeterTariff updates the tariff rate and class for a meter
func (s *MeterServ) UpdateMeterTariff(ctx context.Context, req *UpdateTariffRequest) error {
	exists, _, err := s.repo.MeterExists(ctx, req.MeterNumber)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("meter not found")
	}

	updates := map[string]interface{}{
		"tariff_rate":  req.TariffRate,
		"tariff_class": req.TariffClass,
	}

	return s.repo.UpdateMeterFields(ctx, req.MeterNumber, updates)
}

// SearchMeters searches for meters by query string
func (s *MeterServ) SearchMeters(ctx context.Context, query string, limit, offset int) ([]MeterDetailsResponse, error) {
	meters, err := s.repo.SearchMeters(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	var results []MeterDetailsResponse
	for _, meter := range meters {
		results = append(results, MeterDetailsResponse{
			MeterNumber:         meter.MeterNumber,
			AccountNumber:       meter.AccountNumber,
			CustomerName:        meter.CustomerName,
			CustomerPhone:       meter.CustomerPhone,
			MeterType:           string(meter.MeterType),
			Status:              string(meter.Status),
			TariffClass:         string(meter.TariffClass),
			Address:             meter.Address,
			State:               meter.State,
			DiscoCode:           meter.DiscoCode,
			CurrentBalance:      meter.CurrentBalance,
			TotalUnitsPurchased: meter.TotalUnitsPurchased,
			TotalAmountSpent:    meter.TotalAmountSpent,
			LastVendDate:        meter.LastVendDate,
		})
	}

	return results, nil
}

// PurchaseUnits handles the purchase of electricity units
func (s *MeterServ) PurchaseUnits(ctx context.Context, req *PurchaseUnitsRequest) (*PurchaseUnitsResponse, error) {
	// Validate meter
	meter, err := s.repo.FetchMeterByNumber(ctx, req.MeterNumber)
	if err != nil {
		return nil, err
	}

	if !meter.CanVend() {
		return nil, fmt.Errorf("meter status '%s' does not allow vending", meter.Status)
	}

	// Calculate charges
	amountPaid := req.Amount
	vat := amountPaid * (meter.VATPercent / 100)
	serviceCharge := amountPaid * 0.01 // 1% service charge (adjust as needed)

	// Handle debt recovery (if any)
	debtRecovered := 0.0
	if meter.DebtAmount > 0 {
		// Deduct up to 50% of amount for debt recovery
		maxDebtDeduction := amountPaid * 0.5
		debtRecovered = meter.DebtAmount
		if debtRecovered > maxDebtDeduction {
			debtRecovered = maxDebtDeduction
		}
	}

	// Calculate energy amount and units
	energyAmount := amountPaid - vat - serviceCharge - debtRecovered
	if energyAmount <= 0 {
		return nil, errors.New("insufficient amount after deductions")
	}

	unitsPurchased := energyAmount / meter.TariffRate

	// Increment TID
	tid, err := s.repo.IncrementTID(ctx, meter.MeterNumber)
	if err != nil {
		return nil, err
	}

	// Generate token
	token, err := s.GenerateToken(ctx, meter.MeterNumber, unitsPurchased, tid)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Create transaction
	now := time.Now()
	transactionRef := s.GenerateTransactionRef()
	transaction := &models.Transaction{
		TransactionRef:   transactionRef,
		MeterNumber:      meter.MeterNumber,
		AccountNumber:    meter.AccountNumber,
		CustomerName:     meter.CustomerName,
		CustomerPhone:    req.CustomerPhone,
		CustomerEmail:    req.CustomerEmail,
		Type:             models.TransactionTypeVend,
		Status:           models.TransactionStatusSuccess,
		AmountPaid:       amountPaid,
		UnitsPurchased:   unitsPurchased,
		TariffRate:       meter.TariffRate,
		VAT:              vat,
		ServiceCharge:    serviceCharge,
		DebtRecovered:    debtRecovered,
		EnergyAmount:     energyAmount,
		Token:            token,
		TokenGenerated:   true,
		TokenGeneratedAt: &now,
		TID:              tid,
		PaymentMethod:    models.PaymentMethod(req.PaymentMethod),
		PaymentProvider:  req.PaymentProvider,
		DiscoCode:        meter.DiscoCode,
		TariffClass:      string(meter.TariffClass),
		PaidAt:           &now,
		ProcessedAt:      &now,
	}

	if err := s.repo.CreateTransaction(ctx, transaction); err != nil {
		return nil, err
	}

	// Update meter
	updates := map[string]interface{}{
		"current_balance":       meter.CurrentBalance + unitsPurchased,
		"total_units_purchased": meter.TotalUnitsPurchased + unitsPurchased,
		"total_amount_spent":    meter.TotalAmountSpent + amountPaid,
		"debt_amount":           meter.DebtAmount - debtRecovered,
		"last_vend_date":        now,
		"last_token_generated":  token,
	}

	if err := s.repo.UpdateMeterFields(ctx, meter.MeterNumber, updates); err != nil {
		return nil, err
	}

	return &PurchaseUnitsResponse{
		TransactionRef:  transactionRef,
		MeterNumber:     meter.MeterNumber,
		CustomerName:    meter.CustomerName,
		AccountNumber:   meter.AccountNumber,
		AmountPaid:      amountPaid,
		UnitsPurchased:  unitsPurchased,
		Token:           token,
		TariffRate:      meter.TariffRate,
		VAT:             vat,
		ServiceCharge:   serviceCharge,
		DebtRecovered:   debtRecovered,
		EnergyAmount:    energyAmount,
		Status:          string(models.TransactionStatusSuccess),
		TransactionDate: now,
		DiscoCode:       meter.DiscoCode,
		Address:         meter.Address,
	}, nil
}

// RechargeWithToken applies a token to a meter (for when customer enters token on physical meter)
func (s *MeterServ) RechargeWithToken(ctx context.Context, req *RechargeTokenRequest) (*RechargeTokenResponse, error) {
	meter, err := s.repo.FetchMeterByNumber(ctx, req.MeterNumber)
	if err != nil {
		return nil, err
	}

	// In a real implementation, you would decode and validate the token here
	// For now, we'll look up the transaction by token
	// This is simplified - in production you'd decrypt the token and validate it

	// Find transaction with this token
	var transaction *models.Transaction
	transactions, _, err := s.repo.GetTransactionsByMeter(ctx, req.MeterNumber, 100, 0)
	if err != nil {
		return nil, err
	}

	for _, t := range transactions {
		if t.Token == req.Token && t.Status == models.TransactionStatusSuccess {
			transaction = &t
			break
		}
	}

	if transaction == nil {
		return nil, errors.New("invalid or already used token")
	}

	previousBalance := meter.CurrentBalance

	return &RechargeTokenResponse{
		MeterNumber:     meter.MeterNumber,
		CustomerName:    meter.CustomerName,
		UnitsAdded:      transaction.UnitsPurchased,
		PreviousBalance: previousBalance,
		NewBalance:      previousBalance + transaction.UnitsPurchased,
		Status:          "success",
		Message:         "Token applied successfully",
		TransactionRef:  transaction.TransactionRef,
		TokenAppliedAt:  time.Now(),
	}, nil
}

// GenerateToken generates an STS token for electricity units
func (s *MeterServ) GenerateToken(ctx context.Context, meterNumber string, units float64, tid int64) (string, error) {
	// Convert units to integer (kWh)
	unitInt := int64(units * 100) // Store in 0.01 kWh precision

	// Generate random value for security
	random := rand.Int63n(0xFFFF)

	// Use the existing encoding logic
	utils.EncodeToken(unitInt, tid, random)

	// For now, return a formatted token (20 digits grouped in 5s)
	// In production, this should use proper STS encryption
	token := fmt.Sprintf("%04d-%04d-%04d-%04d-%04d",
		(tid % 10000),
		(unitInt % 10000),
		(random % 10000),
		((tid + unitInt) % 10000),
		((tid * unitInt) % 10000))

	return token, nil
}

// GetTransactionHistory retrieves transaction history for a meter
func (s *MeterServ) GetTransactionHistory(ctx context.Context, req *TransactionHistoryRequest) (*TransactionHistoryResponse, error) {
	var transactions []models.Transaction
	var total int64
	var err error

	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset := req.Offset
	if offset < 0 {
		offset = 0
	}

	// Check if date range is specified
	if req.StartDate != nil && req.EndDate != nil {
		transactions, total, err = s.repo.GetTransactionsByDateRange(ctx, req.MeterNumber, *req.StartDate, *req.EndDate, limit, offset)
	} else {
		transactions, total, err = s.repo.GetTransactionsByMeter(ctx, req.MeterNumber, limit, offset)
	}

	if err != nil {
		return nil, err
	}

	var results []TransactionResponse
	for _, t := range transactions {
		results = append(results, TransactionResponse{
			TransactionRef:   t.TransactionRef,
			MeterNumber:      t.MeterNumber,
			AccountNumber:    t.AccountNumber,
			CustomerName:     t.CustomerName,
			Type:             string(t.Type),
			Status:           string(t.Status),
			AmountPaid:       t.AmountPaid,
			UnitsPurchased:   t.UnitsPurchased,
			Token:            t.Token,
			TariffRate:       t.TariffRate,
			VAT:              t.VAT,
			ServiceCharge:    t.ServiceCharge,
			DebtRecovered:    t.DebtRecovered,
			EnergyAmount:     t.EnergyAmount,
			PaymentMethod:    string(t.PaymentMethod),
			PaymentReference: t.PaymentReference,
			DiscoCode:        t.DiscoCode,
			CreatedAt:        t.CreatedAt,
			PaidAt:           t.PaidAt,
			ProcessedAt:      t.ProcessedAt,
		})
	}

	return &TransactionHistoryResponse{
		Transactions: results,
		Total:        total,
		Limit:        limit,
		Offset:       offset,
	}, nil
}

// GetTransactionByRef retrieves a single transaction by reference
func (s *MeterServ) GetTransactionByRef(ctx context.Context, transactionRef string) (*TransactionResponse, error) {
	transaction, err := s.repo.GetTransactionByRef(ctx, transactionRef)
	if err != nil {
		return nil, err
	}

	return &TransactionResponse{
		TransactionRef:   transaction.TransactionRef,
		MeterNumber:      transaction.MeterNumber,
		AccountNumber:    transaction.AccountNumber,
		CustomerName:     transaction.CustomerName,
		Type:             string(transaction.Type),
		Status:           string(transaction.Status),
		AmountPaid:       transaction.AmountPaid,
		UnitsPurchased:   transaction.UnitsPurchased,
		Token:            transaction.Token,
		TariffRate:       transaction.TariffRate,
		VAT:              transaction.VAT,
		ServiceCharge:    transaction.ServiceCharge,
		DebtRecovered:    transaction.DebtRecovered,
		EnergyAmount:     transaction.EnergyAmount,
		PaymentMethod:    string(transaction.PaymentMethod),
		PaymentReference: transaction.PaymentReference,
		DiscoCode:        transaction.DiscoCode,
		CreatedAt:        transaction.CreatedAt,
		PaidAt:           transaction.PaidAt,
		ProcessedAt:      transaction.ProcessedAt,
	}, nil
}

// GetMeterStatistics retrieves statistics for a meter
func (s *MeterServ) GetMeterStatistics(ctx context.Context, meterNumber string) (*MeterStatisticsResponse, error) {
	meter, err := s.repo.FetchMeterByNumber(ctx, meterNumber)
	if err != nil {
		return nil, err
	}

	stats, err := s.repo.GetMeterStatistics(ctx, meterNumber)
	if err != nil {
		return nil, err
	}

	return &MeterStatisticsResponse{
		MeterNumber:         meterNumber,
		TotalTransactions:   stats["total_transactions"].(int64),
		TotalUnitsPurchased: stats["total_units_purchased"].(float64),
		TotalAmountSpent:    stats["total_amount_spent"].(float64),
		AverageVendAmount:   stats["average_vend_amount"].(float64),
		LastVendDate:        meter.LastVendDate,
		CurrentBalance:      meter.CurrentBalance,
		DebtAmount:          meter.DebtAmount,
	}, nil
}

// GenerateMeterNumber generates a unique meter number
func (s *MeterServ) GenerateMeterNumber() string {
	// Nigerian meter numbers are typically 11-13 digits
	// Format: YYMMDD + 5-7 random digits
	now := time.Now()
	datePrefix := now.Format("060102") // YYMMDD
	randomSuffix := rand.Intn(9999999)
	return fmt.Sprintf("%s%07d", datePrefix, randomSuffix)
}

// GenerateTransactionRef generates a unique transaction reference
func (s *MeterServ) GenerateTransactionRef() string {
	// Format: TXN-YYYYMMDDHHMMSS-RANDOM
	now := time.Now()
	timestamp := now.Format("20060102150405")
	random := rand.Intn(99999)
	return fmt.Sprintf("TXN-%s-%05d", timestamp, random)
}

// AddMeter is a legacy method - use RegisterMeter instead
func (s *MeterServ) AddMeter() *apperrs.AppError {
	return nil
}

// GenerateMeterCode is a legacy method - use GenerateMeterNumber instead
func (s *MeterServ) GenerateMeterCode() (string, *apperrs.AppError) {
	return s.GenerateMeterNumber(), nil
}
