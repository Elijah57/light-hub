package meter

import "time"

// RegisterMeterRequest represents a request to register a new meter
type RegisterMeterRequest struct {
	MeterNumber   string  `json:"meter_number" validate:"required"`
	AccountNumber string  `json:"account_number" validate:"required"`
	CustomerName  string  `json:"customer_name" validate:"required"`
	CustomerPhone string  `json:"customer_phone" validate:"required"`
	CustomerEmail string  `json:"customer_email" validate:"email"`
	MeterType     string  `json:"meter_type" validate:"required,oneof=prepaid postpaid"`
	TariffClass   string  `json:"tariff_class" validate:"required,oneof=residential commercial industrial special government"`
	Address       string  `json:"address" validate:"required"`
	State         string  `json:"state" validate:"required"`
	LGA           string  `json:"lga" validate:"required"`
	DiscoCode     string  `json:"disco_code" validate:"required"`
	TariffRate    float64 `json:"tariff_rate" validate:"required,gt=0"`
}

// PurchaseUnitsRequest represents a request to purchase electricity units
type PurchaseUnitsRequest struct {
	MeterNumber     string  `json:"meter_number" validate:"required"`
	Amount          float64 `json:"amount" validate:"required,gt=0"`
	PaymentMethod   string  `json:"payment_method" validate:"required"`
	PaymentProvider string  `json:"payment_provider"`
	CustomerPhone   string  `json:"customer_phone"`
	CustomerEmail   string  `json:"customer_email"`
}

// PurchaseUnitsResponse represents the response after purchasing units
type PurchaseUnitsResponse struct {
	TransactionRef  string    `json:"transaction_ref"`
	MeterNumber     string    `json:"meter_number"`
	CustomerName    string    `json:"customer_name"`
	AccountNumber   string    `json:"account_number"`
	AmountPaid      float64   `json:"amount_paid"`
	UnitsPurchased  float64   `json:"units_purchased"`
	Token           string    `json:"token"`
	TariffRate      float64   `json:"tariff_rate"`
	VAT             float64   `json:"vat"`
	ServiceCharge   float64   `json:"service_charge"`
	DebtRecovered   float64   `json:"debt_recovered"`
	EnergyAmount    float64   `json:"energy_amount"`
	Status          string    `json:"status"`
	TransactionDate time.Time `json:"transaction_date"`
	DiscoCode       string    `json:"disco_code"`
	Address         string    `json:"address"`
}

// MeterDetailsResponse represents detailed information about a meter
type MeterDetailsResponse struct {
	MeterNumber         string     `json:"meter_number"`
	AccountNumber       string     `json:"account_number"`
	CustomerName        string     `json:"customer_name"`
	CustomerPhone       string     `json:"customer_phone"`
	CustomerEmail       string     `json:"customer_email"`
	MeterType           string     `json:"meter_type"`
	Status              string     `json:"status"`
	TariffClass         string     `json:"tariff_class"`
	Address             string     `json:"address"`
	State               string     `json:"state"`
	LGA                 string     `json:"lga"`
	DiscoCode           string     `json:"disco_code"`
	CurrentBalance      float64    `json:"current_balance"`
	TotalUnitsPurchased float64    `json:"total_units_purchased"`
	TotalAmountSpent    float64    `json:"total_amount_spent"`
	DebtAmount          float64    `json:"debt_amount"`
	TariffRate          float64    `json:"tariff_rate"`
	VATPercent          float64    `json:"vat_percent"`
	LastVendDate        *time.Time `json:"last_vend_date"`
	ActivatedAt         *time.Time `json:"activated_at"`
	InstallationDate    *time.Time `json:"installation_date"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// MeterBalanceResponse represents the current balance of a meter
type MeterBalanceResponse struct {
	MeterNumber    string     `json:"meter_number"`
	CustomerName   string     `json:"customer_name"`
	AccountNumber  string     `json:"account_number"`
	CurrentBalance float64    `json:"current_balance"`
	DebtAmount     float64    `json:"debt_amount"`
	Status         string     `json:"status"`
	TariffRate     float64    `json:"tariff_rate"`
	LastVendDate   *time.Time `json:"last_vend_date"`
}

// TransactionHistoryRequest represents a request for transaction history
type TransactionHistoryRequest struct {
	MeterNumber string     `json:"meter_number" validate:"required"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Status      string     `json:"status"`
	Limit       int        `json:"limit"`
	Offset      int        `json:"offset"`
}

// TransactionResponse represents a single transaction
type TransactionResponse struct {
	TransactionRef   string     `json:"transaction_ref"`
	MeterNumber      string     `json:"meter_number"`
	AccountNumber    string     `json:"account_number"`
	CustomerName     string     `json:"customer_name"`
	Type             string     `json:"type"`
	Status           string     `json:"status"`
	AmountPaid       float64    `json:"amount_paid"`
	UnitsPurchased   float64    `json:"units_purchased"`
	Token            string     `json:"token"`
	TariffRate       float64    `json:"tariff_rate"`
	VAT              float64    `json:"vat"`
	ServiceCharge    float64    `json:"service_charge"`
	DebtRecovered    float64    `json:"debt_recovered"`
	EnergyAmount     float64    `json:"energy_amount"`
	PaymentMethod    string     `json:"payment_method"`
	PaymentReference string     `json:"payment_reference"`
	DiscoCode        string     `json:"disco_code"`
	CreatedAt        time.Time  `json:"created_at"`
	PaidAt           *time.Time `json:"paid_at"`
	ProcessedAt      *time.Time `json:"processed_at"`
}

// TransactionHistoryResponse represents a list of transactions
type TransactionHistoryResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Total        int64                 `json:"total"`
	Limit        int                   `json:"limit"`
	Offset       int                   `json:"offset"`
}

// UpdateMeterStatusRequest represents a request to update meter status
type UpdateMeterStatusRequest struct {
	MeterNumber string `json:"meter_number" validate:"required"`
	Status      string `json:"status" validate:"required,oneof=active inactive suspended disconnected"`
	Reason      string `json:"reason"`
}

// RechargeTokenRequest represents a request to apply a token to a meter
type RechargeTokenRequest struct {
	MeterNumber string `json:"meter_number" validate:"required"`
	Token       string `json:"token" validate:"required"`
}

// RechargeTokenResponse represents the response after applying a token
type RechargeTokenResponse struct {
	MeterNumber     string    `json:"meter_number"`
	CustomerName    string    `json:"customer_name"`
	UnitsAdded      float64   `json:"units_added"`
	PreviousBalance float64   `json:"previous_balance"`
	NewBalance      float64   `json:"new_balance"`
	Status          string    `json:"status"`
	Message         string    `json:"message"`
	TransactionRef  string    `json:"transaction_ref"`
	TokenAppliedAt  time.Time `json:"token_applied_at"`
}

// ValidateMeterRequest represents a request to validate a meter
type ValidateMeterRequest struct {
	MeterNumber string `json:"meter_number" validate:"required"`
}

// ValidateMeterResponse represents the response after validating a meter
type ValidateMeterResponse struct {
	MeterNumber   string `json:"meter_number"`
	AccountNumber string `json:"account_number"`
	CustomerName  string `json:"customer_name"`
	Address       string `json:"address"`
	MeterType     string `json:"meter_type"`
	TariffClass   string `json:"tariff_class"`
	Status        string `json:"status"`
	DiscoCode     string `json:"disco_code"`
	IsValid       bool   `json:"is_valid"`
	Message       string `json:"message"`
}

// UpdateTariffRequest represents a request to update meter tariff
type UpdateTariffRequest struct {
	MeterNumber string  `json:"meter_number" validate:"required"`
	TariffRate  float64 `json:"tariff_rate" validate:"required,gt=0"`
	TariffClass string  `json:"tariff_class" validate:"required,oneof=residential commercial industrial special government"`
}

// MeterStatisticsResponse represents statistics for a meter
type MeterStatisticsResponse struct {
	MeterNumber         string     `json:"meter_number"`
	TotalTransactions   int64      `json:"total_transactions"`
	TotalUnitsPurchased float64    `json:"total_units_purchased"`
	TotalAmountSpent    float64    `json:"total_amount_spent"`
	AverageVendAmount   float64    `json:"average_vend_amount"`
	LastVendDate        *time.Time `json:"last_vend_date"`
	CurrentBalance      float64    `json:"current_balance"`
	DebtAmount          float64    `json:"debt_amount"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
