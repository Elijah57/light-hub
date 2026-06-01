package meter

import (
	"context"
	"errors"
	"time"

	"github.com/Elijah57/light-hub/internal/models"
	"gorm.io/gorm"
)

// MeterRepository defines the interface for meter operations
type MeterRepository interface {
	// Meter Operations
	FetchMeterByNumber(ctx context.Context, meterNumber string) (*models.Meter, error)
	MeterExists(ctx context.Context, meterNumber string) (bool, *models.Meter, error)
	AddNewMeter(ctx context.Context, meter *models.Meter) error
	UpdateMeterFields(ctx context.Context, meterNumber string, updates map[string]interface{}) error
	UpdateMeterBalance(ctx context.Context, meterNumber string, balanceChange float64) error
	UpdateMeterStatus(ctx context.Context, meterNumber string, status models.MeterStatus) error
	GetMetersByStatus(ctx context.Context, status models.MeterStatus, limit, offset int) ([]models.Meter, error)
	GetMetersByDiscoCode(ctx context.Context, discoCode string, limit, offset int) ([]models.Meter, error)
	SearchMeters(ctx context.Context, query string, limit, offset int) ([]models.Meter, error)
	IncrementTID(ctx context.Context, meterNumber string) (int64, error)

	// Transaction Operations
	CreateTransaction(ctx context.Context, transaction *models.Transaction) error
	GetTransactionByRef(ctx context.Context, transactionRef string) (*models.Transaction, error)
	GetTransactionsByMeter(ctx context.Context, meterNumber string, limit, offset int) ([]models.Transaction, int64, error)
	GetTransactionsByStatus(ctx context.Context, status models.TransactionStatus, limit, offset int) ([]models.Transaction, error)
	GetTransactionsByDateRange(ctx context.Context, meterNumber string, startDate, endDate time.Time, limit, offset int) ([]models.Transaction, int64, error)
	UpdateTransactionStatus(ctx context.Context, transactionRef string, status models.TransactionStatus) error
	UpdateTransaction(ctx context.Context, transactionRef string, updates map[string]interface{}) error
	GetMeterStatistics(ctx context.Context, meterNumber string) (map[string]interface{}, error)

	// Advanced Operations
	GetRecentTransactions(ctx context.Context, meterNumber string, limit int) ([]models.Transaction, error)
	GetSuccessfulTransactions(ctx context.Context, meterNumber string, limit, offset int) ([]models.Transaction, int64, error)
	GetPendingTransactions(ctx context.Context, limit int) ([]models.Transaction, error)
	BulkUpdateMeterStatus(ctx context.Context, meterNumbers []string, status models.MeterStatus) error
}

// MeterRepo implements the MeterRepository interface
type MeterRepo struct {
	db *gorm.DB
}

// NewMeterRepository creates a new meter repository
func NewMeterRepository(db *gorm.DB) MeterRepository {
	return &MeterRepo{db: db}
}

// FetchMeterByNumber retrieves a meter by its meter number
func (r *MeterRepo) FetchMeterByNumber(ctx context.Context, meterNumber string) (*models.Meter, error) {
	var meter models.Meter
	err := r.db.WithContext(ctx).Where("meter_number = ?", meterNumber).First(&meter).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("meter not found")
		}
		return nil, err
	}
	return &meter, nil
}

// MeterExists checks if a meter exists and returns it if found
func (r *MeterRepo) MeterExists(ctx context.Context, meterNumber string) (bool, *models.Meter, error) {
	var meter models.Meter
	err := r.db.WithContext(ctx).Where("meter_number = ?", meterNumber).First(&meter).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil, nil
		}
		return false, nil, err
	}
	return true, &meter, nil
}

// AddNewMeter creates a new meter in the database
func (r *MeterRepo) AddNewMeter(ctx context.Context, meter *models.Meter) error {
	return r.db.WithContext(ctx).Create(meter).Error
}

// UpdateMeterFields updates specific fields of a meter
func (r *MeterRepo) UpdateMeterFields(ctx context.Context, meterNumber string, updates map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&models.Meter{}).Where("meter_number = ?", meterNumber).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("meter not found")
	}
	return nil
}

// UpdateMeterBalance updates the balance of a meter (can be positive or negative)
func (r *MeterRepo) UpdateMeterBalance(ctx context.Context, meterNumber string, balanceChange float64) error {
	return r.db.WithContext(ctx).Model(&models.Meter{}).
		Where("meter_number = ?", meterNumber).
		Update("current_balance", gorm.Expr("current_balance + ?", balanceChange)).Error
}

// UpdateMeterStatus updates the status of a meter
func (r *MeterRepo) UpdateMeterStatus(ctx context.Context, meterNumber string, status models.MeterStatus) error {
	return r.UpdateMeterFields(ctx, meterNumber, map[string]interface{}{
		"status": status,
	})
}

// GetMetersByStatus retrieves meters by their status
func (r *MeterRepo) GetMetersByStatus(ctx context.Context, status models.MeterStatus, limit, offset int) ([]models.Meter, error) {
	var meters []models.Meter
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&meters).Error
	return meters, err
}

// GetMetersByDiscoCode retrieves meters by distribution company code
func (r *MeterRepo) GetMetersByDiscoCode(ctx context.Context, discoCode string, limit, offset int) ([]models.Meter, error) {
	var meters []models.Meter
	err := r.db.WithContext(ctx).
		Where("disco_code = ?", discoCode).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&meters).Error
	return meters, err
}

// SearchMeters searches for meters by customer name, meter number, or account number
func (r *MeterRepo) SearchMeters(ctx context.Context, query string, limit, offset int) ([]models.Meter, error) {
	var meters []models.Meter
	searchQuery := "%" + query + "%"
	err := r.db.WithContext(ctx).
		Where("meter_number LIKE ? OR account_number LIKE ? OR customer_name LIKE ?", searchQuery, searchQuery, searchQuery).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&meters).Error
	return meters, err
}

// IncrementTID increments and returns the new TID for a meter (thread-safe)
func (r *MeterRepo) IncrementTID(ctx context.Context, meterNumber string) (int64, error) {
	var meter models.Meter

	// Use transaction to ensure thread-safety
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the row for update
		if err := tx.Clauses(gorm.Locking{Strength: "UPDATE"}).
			Where("meter_number = ?", meterNumber).
			First(&meter).Error; err != nil {
			return err
		}

		// Increment the TID
		meter.TIDCounter++

		// Update the meter
		if err := tx.Model(&meter).Update("tid_counter", meter.TIDCounter).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	return meter.TIDCounter, nil
}

// CreateTransaction creates a new transaction record
func (r *MeterRepo) CreateTransaction(ctx context.Context, transaction *models.Transaction) error {
	return r.db.WithContext(ctx).Create(transaction).Error
}

// GetTransactionByRef retrieves a transaction by its reference
func (r *MeterRepo) GetTransactionByRef(ctx context.Context, transactionRef string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.WithContext(ctx).
		Preload("Meter").
		Where("transaction_ref = ?", transactionRef).
		First(&transaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}
	return &transaction, nil
}

// GetTransactionsByMeter retrieves all transactions for a specific meter
func (r *MeterRepo) GetTransactionsByMeter(ctx context.Context, meterNumber string, limit, offset int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("meter_number = ?", meterNumber)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&transactions).Error

	return transactions, total, err
}

// GetTransactionsByStatus retrieves transactions by their status
func (r *MeterRepo) GetTransactionsByStatus(ctx context.Context, status models.TransactionStatus, limit, offset int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&transactions).Error
	return transactions, err
}

// GetTransactionsByDateRange retrieves transactions within a date range for a meter
func (r *MeterRepo) GetTransactionsByDateRange(ctx context.Context, meterNumber string, startDate, endDate time.Time, limit, offset int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("meter_number = ? AND created_at BETWEEN ? AND ?", meterNumber, startDate, endDate)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&transactions).Error

	return transactions, total, err
}

// UpdateTransactionStatus updates the status of a transaction
func (r *MeterRepo) UpdateTransactionStatus(ctx context.Context, transactionRef string, status models.TransactionStatus) error {
	return r.UpdateTransaction(ctx, transactionRef, map[string]interface{}{
		"status": status,
	})
}

// UpdateTransaction updates specific fields of a transaction
func (r *MeterRepo) UpdateTransaction(ctx context.Context, transactionRef string, updates map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("transaction_ref = ?", transactionRef).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("transaction not found")
	}
	return nil
}

// GetMeterStatistics retrieves statistics for a specific meter
func (r *MeterRepo) GetMeterStatistics(ctx context.Context, meterNumber string) (map[string]interface{}, error) {
	var stats struct {
		TotalTransactions   int64
		TotalUnitsPurchased float64
		TotalAmountSpent    float64
		AverageVendAmount   float64
	}

	err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("meter_number = ? AND status = ?", meterNumber, models.TransactionStatusSuccess).
		Select(`
			COUNT(*) as total_transactions,
			COALESCE(SUM(units_purchased), 0) as total_units_purchased,
			COALESCE(SUM(amount_paid), 0) as total_amount_spent,
			COALESCE(AVG(amount_paid), 0) as average_vend_amount
		`).
		Scan(&stats).Error

	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"total_transactions":    stats.TotalTransactions,
		"total_units_purchased": stats.TotalUnitsPurchased,
		"total_amount_spent":    stats.TotalAmountSpent,
		"average_vend_amount":   stats.AverageVendAmount,
	}

	return result, nil
}

// GetRecentTransactions retrieves the most recent transactions for a meter
func (r *MeterRepo) GetRecentTransactions(ctx context.Context, meterNumber string, limit int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.WithContext(ctx).
		Where("meter_number = ?", meterNumber).
		Limit(limit).
		Order("created_at DESC").
		Find(&transactions).Error
	return transactions, err
}

// GetSuccessfulTransactions retrieves only successful transactions for a meter
func (r *MeterRepo) GetSuccessfulTransactions(ctx context.Context, meterNumber string, limit, offset int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("meter_number = ? AND status = ?", meterNumber, models.TransactionStatusSuccess)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&transactions).Error

	return transactions, total, err
}

// GetPendingTransactions retrieves all pending transactions
func (r *MeterRepo) GetPendingTransactions(ctx context.Context, limit int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.WithContext(ctx).
		Where("status = ?", models.TransactionStatusPending).
		Limit(limit).
		Order("created_at ASC").
		Find(&transactions).Error
	return transactions, err
}

// BulkUpdateMeterStatus updates the status of multiple meters at once
func (r *MeterRepo) BulkUpdateMeterStatus(ctx context.Context, meterNumbers []string, status models.MeterStatus) error {
	return r.db.WithContext(ctx).Model(&models.Meter{}).
		Where("meter_number IN ?", meterNumbers).
		Update("status", status).Error
}
