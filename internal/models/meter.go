package models

import (
	"time"
)

// MeterType represents the type of meter
type MeterType string

const (
	MeterTypePrepaid  MeterType = "prepaid"
	MeterTypePostpaid MeterType = "postpaid"
)

// MeterStatus represents the current status of a meter
type MeterStatus string

const (
	MeterStatusActive       MeterStatus = "active"
	MeterStatusInactive     MeterStatus = "inactive"
	MeterStatusSuspended    MeterStatus = "suspended"
	MeterStatusDisconnected MeterStatus = "disconnected"
	MeterStatusPending      MeterStatus = "pending"
)

// TariffClass represents the customer tariff classification
type TariffClass string

const (
	TariffClassResidential TariffClass = "residential"
	TariffClassCommercial  TariffClass = "commercial"
	TariffClassIndustrial  TariffClass = "industrial"
	TariffClassSpecial     TariffClass = "special"
	TariffClassGovernment  TariffClass = "government"
)

// Meter represents an electricity meter in the Nigerian context
type Meter struct {
	BaseModel
	MeterNumber   string `json:"meter_number" gorm:"type:varchar(20);primarykey;uniqueIndex;not null"`
	AccountNumber string `json:"account_number" gorm:"type:varchar(50);index;not null"`
	CustomerName  string `json:"customer_name" gorm:"type:varchar(255);not null"`
	CustomerPhone string `json:"customer_phone" gorm:"type:varchar(20)"`
	CustomerEmail string `json:"customer_email" gorm:"type:varchar(255)"`

	// Meter Information
	MeterType   MeterType   `json:"meter_type" gorm:"type:varchar(20);not null;default:'prepaid'"`
	Status      MeterStatus `json:"status" gorm:"type:varchar(20);not null;default:'active'"`
	TariffClass TariffClass `json:"tariff_class" gorm:"type:varchar(20);not null;default:'residential'"`

	// Location
	Address   string `json:"address" gorm:"type:text"`
	State     string `json:"state" gorm:"type:varchar(50)"`
	LGA       string `json:"lga" gorm:"type:varchar(100)"`             // Local Government Area
	DiscoCode string `json:"disco_code" gorm:"type:varchar(10);index"` // Distribution Company Code (EKEDC, IKEDC, etc.)

	// Balance and Usage
	CurrentBalance      float64 `json:"current_balance" gorm:"type:decimal(15,2);default:0"`       // in kWh
	TotalUnitsPurchased float64 `json:"total_units_purchased" gorm:"type:decimal(15,2);default:0"` // Lifetime purchases
	TotalAmountSpent    float64 `json:"total_amount_spent" gorm:"type:decimal(15,2);default:0"`    // Lifetime amount
	DebtAmount          float64 `json:"debt_amount" gorm:"type:decimal(15,2);default:0"`           // Outstanding debt

	// Token Generation
	TIDCounter         int64      `json:"tid_counter" gorm:"type:bigint;default:0;not null"` // Token ID Counter for STS
	LastVendDate       *time.Time `json:"last_vend_date" gorm:"default:null"`
	LastTokenGenerated string     `json:"last_token_generated" gorm:"type:varchar(100)"`

	// Tariff Configuration
	TariffRate float64 `json:"tariff_rate" gorm:"type:decimal(10,2);default:0"`  // Rate per kWh in Naira
	VATPercent float64 `json:"vat_percent" gorm:"type:decimal(5,2);default:7.5"` // VAT percentage

	// Metadata
	ActivatedAt         *time.Time `json:"activated_at" gorm:"default:null"`
	LastMaintenanceDate *time.Time `json:"last_maintenance_date" gorm:"default:null"`
	InstallationDate    *time.Time `json:"installation_date" gorm:"default:null"`

	// Relationships
	Transactions []Transaction `json:"transactions,omitempty" gorm:"foreignKey:MeterNumber;references:MeterNumber"`
}

// TableName specifies the table name for Meter
func (Meter) TableName() string {
	return "meters"
}

// IsActive checks if the meter is active
func (m *Meter) IsActive() bool {
	return m.Status == MeterStatusActive
}

// CanVend checks if the meter can receive vending
func (m *Meter) CanVend() bool {
	return m.Status == MeterStatusActive || m.Status == MeterStatusPending
}

// IncrementTID increments the Token ID Counter
func (m *Meter) IncrementTID() {
	m.TIDCounter++
}
