package models

import (
	"time"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeVend          TransactionType = "vend"           // Electricity purchase
	TransactionTypeServiceCharge TransactionType = "service_charge" // Service charge payment
	TransactionTypeDebtRecovery  TransactionType = "debt_recovery"  // Debt payment
	TransactionTypeRefund        TransactionType = "refund"         // Refund transaction
)

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusSuccess   TransactionStatus = "success"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusCancelled TransactionStatus = "cancelled"
	TransactionStatusReversed  TransactionStatus = "reversed"
)

// PaymentMethod represents how the payment was made
type PaymentMethod string

const (
	PaymentMethodCard           PaymentMethod = "card"
	PaymentMethodBankTransfer   PaymentMethod = "bank_transfer"
	PaymentMethodUSSD           PaymentMethod = "ussd"
	PaymentMethodPOS            PaymentMethod = "pos"
	PaymentMethodWallet         PaymentMethod = "wallet"
	PaymentMethodBankBranch     PaymentMethod = "bank_branch"
	PaymentMethodMobileMoney    PaymentMethod = "mobile_money"
	PaymentMethodPaymentGateway PaymentMethod = "payment_gateway"
)

// Transaction represents an electricity purchase or payment transaction
type Transaction struct {
	BaseModel
	TransactionRef string `json:"transaction_ref" gorm:"type:varchar(100);uniqueIndex;not null;primaryKey"`
	MeterNumber    string `json:"meter_number" gorm:"type:varchar(20);index;not null"`
	AccountNumber  string `json:"account_number" gorm:"type:varchar(50);index"`
	CustomerName   string `json:"customer_name" gorm:"type:varchar(255)"`
	CustomerPhone  string `json:"customer_phone" gorm:"type:varchar(20)"`
	CustomerEmail  string `json:"customer_email" gorm:"type:varchar(255)"`

	// Transaction Details
	Type   TransactionType   `json:"type" gorm:"type:varchar(20);not null;default:'vend'"`
	Status TransactionStatus `json:"status" gorm:"type:varchar(20);not null;default:'pending';index"`

	// Financial Information
	AmountPaid     float64 `json:"amount_paid" gorm:"type:decimal(15,2);not null"`      // Total amount paid
	UnitsPurchased float64 `json:"units_purchased" gorm:"type:decimal(15,2);default:0"` // kWh purchased
	TariffRate     float64 `json:"tariff_rate" gorm:"type:decimal(10,2)"`               // Rate at time of purchase
	VAT            float64 `json:"vat" gorm:"type:decimal(15,2);default:0"`             // VAT amount
	ServiceCharge  float64 `json:"service_charge" gorm:"type:decimal(15,2);default:0"`  // Service charge
	DebtRecovered  float64 `json:"debt_recovered" gorm:"type:decimal(15,2);default:0"`  // Debt deducted
	EnergyAmount   float64 `json:"energy_amount" gorm:"type:decimal(15,2)"`             // Amount used for energy

	// Token Information
	Token            string     `json:"token" gorm:"type:varchar(100)"`       // Generated STS token
	TokenGenerated   bool       `json:"token_generated" gorm:"default:false"` // Whether token was generated
	TokenGeneratedAt *time.Time `json:"token_generated_at" gorm:"default:null"`
	TID              int64      `json:"tid" gorm:"type:bigint"` // Token ID used

	// Payment Information
	PaymentMethod    PaymentMethod `json:"payment_method" gorm:"type:varchar(30)"`
	PaymentReference string        `json:"payment_reference" gorm:"type:varchar(100);index"` // External payment ref
	PaymentProvider  string        `json:"payment_provider" gorm:"type:varchar(50)"`         // Paystack, Flutterwave, etc.

	// Metadata
	DiscoCode       string `json:"disco_code" gorm:"type:varchar(10)"`   // Distribution Company
	TariffClass     string `json:"tariff_class" gorm:"type:varchar(20)"` // Customer tariff class
	IPAddress       string `json:"ip_address" gorm:"type:varchar(45)"`
	UserAgent       string `json:"user_agent" gorm:"type:text"`
	ResponseCode    string `json:"response_code" gorm:"type:varchar(10)"`
	ResponseMessage string `json:"response_message" gorm:"type:text"`
	FailureReason   string `json:"failure_reason" gorm:"type:text"`

	// Timestamps
	PaidAt      *time.Time `json:"paid_at" gorm:"default:null"`
	ProcessedAt *time.Time `json:"processed_at" gorm:"default:null"`
	ReversedAt  *time.Time `json:"reversed_at" gorm:"default:null"`

	// Relationships
	Meter *Meter `json:"meter,omitempty" gorm:"foreignKey:MeterNumber;references:MeterNumber"`
}

// TableName specifies the table name for Transaction
func (Transaction) TableName() string {
	return "transactions"
}

// IsSuccessful checks if the transaction was successful
func (t *Transaction) IsSuccessful() bool {
	return t.Status == TransactionStatusSuccess
}

// IsPending checks if the transaction is pending
func (t *Transaction) IsPending() bool {
	return t.Status == TransactionStatusPending
}

// CanReverse checks if the transaction can be reversed
func (t *Transaction) CanReverse() bool {
	return t.Status == TransactionStatusSuccess && t.ReversedAt == nil
}

// MarkAsSuccessful marks the transaction as successful
func (t *Transaction) MarkAsSuccessful() {
	t.Status = TransactionStatusSuccess
	now := time.Now()
	t.ProcessedAt = &now
	if t.PaidAt == nil {
		t.PaidAt = &now
	}
}

// MarkAsFailed marks the transaction as failed
func (t *Transaction) MarkAsFailed(reason string) {
	t.Status = TransactionStatusFailed
	t.FailureReason = reason
	now := time.Now()
	t.ProcessedAt = &now
}

// CalculateUnits calculates units based on amount and tariff
func (t *Transaction) CalculateUnits() float64 {
	if t.TariffRate <= 0 {
		return 0
	}
	// Energy Amount = Amount Paid - VAT - Service Charge + Debt Recovery
	energyAmount := t.AmountPaid - t.VAT - t.ServiceCharge - t.DebtRecovered
	if energyAmount <= 0 {
		return 0
	}
	t.EnergyAmount = energyAmount
	return energyAmount / t.TariffRate
}
