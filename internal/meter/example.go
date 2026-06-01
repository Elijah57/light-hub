package meter

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Elijah57/light-hub/internal/models"
	"gorm.io/gorm"
)

// ExampleUsage demonstrates how to use the meter system
func ExampleUsage(db *gorm.DB) {
	ctx := context.Background()

	// Initialize the components
	repo := NewMeterRepository(db)
	service := NewMeterService(repo)

	// Example 1: Register a new meter
	fmt.Println("=== Example 1: Register New Meter ===")
	registerReq := &RegisterMeterRequest{
		MeterNumber:   "04512345678",
		AccountNumber: "2100123456",
		CustomerName:  "Adebayo Johnson",
		CustomerPhone: "+2348012345678",
		CustomerEmail: "adebayo.johnson@example.com",
		MeterType:     "prepaid",
		TariffClass:   "residential",
		Address:       "15 Admiralty Way, Lekki Phase 1",
		State:         "Lagos",
		LGA:           "Eti-Osa",
		DiscoCode:     "EKEDC",
		TariffRate:    68.00, // ₦68 per kWh
	}

	meterDetails, err := service.RegisterMeter(ctx, registerReq)
	if err != nil {
		log.Printf("Error registering meter: %v", err)
	} else {
		fmt.Printf("Meter registered successfully: %s\n", meterDetails.MeterNumber)
		fmt.Printf("Customer: %s\n", meterDetails.CustomerName)
		fmt.Printf("Status: %s\n", meterDetails.Status)
	}

	// Example 2: Validate meter before purchase
	fmt.Println("\n=== Example 2: Validate Meter ===")
	validation, err := service.ValidateMeter(ctx, "04512345678")
	if err != nil {
		log.Printf("Error validating meter: %v", err)
	} else {
		fmt.Printf("Meter valid: %v\n", validation.IsValid)
		fmt.Printf("Customer: %s\n", validation.CustomerName)
		fmt.Printf("Address: %s\n", validation.Address)
	}

	// Example 3: Purchase electricity units
	fmt.Println("\n=== Example 3: Purchase Electricity Units ===")
	purchaseReq := &PurchaseUnitsRequest{
		MeterNumber:     "04512345678",
		Amount:          5000.00, // ₦5,000
		PaymentMethod:   "card",
		PaymentProvider: "Paystack",
		CustomerPhone:   "+2348012345678",
		CustomerEmail:   "adebayo.johnson@example.com",
	}

	purchase, err := service.PurchaseUnits(ctx, purchaseReq)
	if err != nil {
		log.Printf("Error purchasing units: %v", err)
	} else {
		fmt.Printf("Transaction Ref: %s\n", purchase.TransactionRef)
		fmt.Printf("Amount Paid: ₦%.2f\n", purchase.AmountPaid)
		fmt.Printf("VAT (7.5%%): ₦%.2f\n", purchase.VAT)
		fmt.Printf("Service Charge: ₦%.2f\n", purchase.ServiceCharge)
		fmt.Printf("Energy Amount: ₦%.2f\n", purchase.EnergyAmount)
		fmt.Printf("Units Purchased: %.2f kWh\n", purchase.UnitsPurchased)
		fmt.Printf("Token: %s\n", purchase.Token)
		fmt.Printf("\n*** SEND THIS TOKEN TO CUSTOMER ***\n")
		fmt.Printf("*** Token: %s ***\n", purchase.Token)
	}

	// Example 4: Check meter balance
	fmt.Println("\n=== Example 4: Check Meter Balance ===")
	balance, err := service.GetMeterBalance(ctx, "04512345678")
	if err != nil {
		log.Printf("Error getting balance: %v", err)
	} else {
		fmt.Printf("Meter Number: %s\n", balance.MeterNumber)
		fmt.Printf("Customer: %s\n", balance.CustomerName)
		fmt.Printf("Current Balance: %.2f kWh\n", balance.CurrentBalance)
		fmt.Printf("Debt Amount: ₦%.2f\n", balance.DebtAmount)
		fmt.Printf("Status: %s\n", balance.Status)
	}

	// Example 5: Get transaction history
	fmt.Println("\n=== Example 5: Get Transaction History ===")
	historyReq := &TransactionHistoryRequest{
		MeterNumber: "04512345678",
		Limit:       10,
		Offset:      0,
	}

	history, err := service.GetTransactionHistory(ctx, historyReq)
	if err != nil {
		log.Printf("Error getting history: %v", err)
	} else {
		fmt.Printf("Total Transactions: %d\n", history.Total)
		for i, txn := range history.Transactions {
			fmt.Printf("\n[%d] Transaction: %s\n", i+1, txn.TransactionRef)
			fmt.Printf("    Date: %s\n", txn.CreatedAt.Format("2006-01-02 15:04:05"))
			fmt.Printf("    Amount: ₦%.2f\n", txn.AmountPaid)
			fmt.Printf("    Units: %.2f kWh\n", txn.UnitsPurchased)
			fmt.Printf("    Status: %s\n", txn.Status)
			fmt.Printf("    Token: %s\n", txn.Token)
		}
	}

	// Example 6: Get meter statistics
	fmt.Println("\n=== Example 6: Get Meter Statistics ===")
	stats, err := service.GetMeterStatistics(ctx, "04512345678")
	if err != nil {
		log.Printf("Error getting statistics: %v", err)
	} else {
		fmt.Printf("Total Transactions: %d\n", stats.TotalTransactions)
		fmt.Printf("Total Units Purchased: %.2f kWh\n", stats.TotalUnitsPurchased)
		fmt.Printf("Total Amount Spent: ₦%.2f\n", stats.TotalAmountSpent)
		fmt.Printf("Average Vend Amount: ₦%.2f\n", stats.AverageVendAmount)
		fmt.Printf("Current Balance: %.2f kWh\n", stats.CurrentBalance)
	}
}

// ExampleDirectDatabaseOperations shows direct database operations
func ExampleDirectDatabaseOperations(db *gorm.DB) {
	ctx := context.Background()
	repo := NewMeterRepository(db)

	// Example: Create meter directly
	fmt.Println("=== Direct Database Operations ===")

	now := time.Now()
	meter := &models.Meter{
		MeterNumber:   "04587654321",
		AccountNumber: "2100987654",
		CustomerName:  "Chioma Okafor",
		CustomerPhone: "+2348098765432",
		CustomerEmail: "chioma.okafor@example.com",
		MeterType:     models.MeterTypePrepaid,
		Status:        models.MeterStatusActive,
		TariffClass:   models.TariffClassCommercial,
		Address:       "Plot 25, Industrial Estate, Ikeja",
		State:         "Lagos",
		LGA:           "Ikeja",
		DiscoCode:     "IKEDC",
		TariffRate:    95.00, // Commercial rate
		VATPercent:    7.5,
		ActivatedAt:   &now,
		TIDCounter:    0,
	}

	if err := repo.AddNewMeter(ctx, meter); err != nil {
		log.Printf("Error creating meter: %v", err)
	} else {
		fmt.Printf("Meter created: %s\n", meter.MeterNumber)
	}

	// Example: Search meters
	meters, err := repo.SearchMeters(ctx, "Chioma", 10, 0)
	if err != nil {
		log.Printf("Error searching meters: %v", err)
	} else {
		fmt.Printf("Found %d meters\n", len(meters))
		for _, m := range meters {
			fmt.Printf("- %s: %s\n", m.MeterNumber, m.CustomerName)
		}
	}

	// Example: Update meter status
	err = repo.UpdateMeterStatus(ctx, "04587654321", models.MeterStatusActive)
	if err != nil {
		log.Printf("Error updating status: %v", err)
	} else {
		fmt.Println("Meter status updated successfully")
	}

	// Example: Get meters by DISCO
	discoMeters, err := repo.GetMetersByDiscoCode(ctx, "EKEDC", 50, 0)
	if err != nil {
		log.Printf("Error getting DISCO meters: %v", err)
	} else {
		fmt.Printf("EKEDC has %d meters\n", len(discoMeters))
	}
}

// ExampleScenarios demonstrates real-world scenarios
func ExampleScenarios() {
	fmt.Println("\n=== Nigerian Electricity Vending Scenarios ===")

	// Scenario 1: First-time purchase
	fmt.Println("\n--- Scenario 1: First-time Customer ---")
	fmt.Println("Customer: New prepaid meter customer")
	fmt.Println("Action: First electricity purchase")
	fmt.Println("Amount: ₦10,000")
	fmt.Println("\nCalculation:")
	fmt.Println("  Gross Amount:     ₦10,000.00")
	fmt.Println("  VAT (7.5%):       -₦750.00")
	fmt.Println("  Service Charge:   -₦100.00")
	fmt.Println("  Debt Recovery:    -₦0.00")
	fmt.Println("  ----------------------------")
	fmt.Println("  Energy Amount:    ₦9,150.00")
	fmt.Println("  Rate (₦68/kWh):   ÷₦68.00")
	fmt.Println("  ----------------------------")
	fmt.Println("  Units:            134.56 kWh")
	fmt.Println("\nToken: 1234-5678-9012-3456-7890")

	// Scenario 2: Customer with debt
	fmt.Println("\n--- Scenario 2: Customer with Outstanding Debt ---")
	fmt.Println("Customer: Has ₦2,000 outstanding debt")
	fmt.Println("Action: Purchase ₦5,000 worth of electricity")
	fmt.Println("\nCalculation:")
	fmt.Println("  Gross Amount:     ₦5,000.00")
	fmt.Println("  VAT (7.5%):       -₦375.00")
	fmt.Println("  Service Charge:   -₦50.00")
	fmt.Println("  Debt Recovery:    -₦2,000.00  (cleared)")
	fmt.Println("  ----------------------------")
	fmt.Println("  Energy Amount:    ₦2,575.00")
	fmt.Println("  Rate (₦68/kWh):   ÷₦68.00")
	fmt.Println("  ----------------------------")
	fmt.Println("  Units:            37.87 kWh")
	fmt.Println("\nNote: Debt cleared! Next purchase will have more units.")

	// Scenario 3: Commercial customer
	fmt.Println("\n--- Scenario 3: Commercial Customer ---")
	fmt.Println("Customer: Shop owner (Commercial tariff)")
	fmt.Println("Action: Purchase ₦20,000 worth of electricity")
	fmt.Println("Tariff: ₦95/kWh (Commercial rate)")
	fmt.Println("\nCalculation:")
	fmt.Println("  Gross Amount:     ₦20,000.00")
	fmt.Println("  VAT (7.5%):       -₦1,500.00")
	fmt.Println("  Service Charge:   -₦200.00")
	fmt.Println("  Debt Recovery:    -₦0.00")
	fmt.Println("  ----------------------------")
	fmt.Println("  Energy Amount:    ₦18,300.00")
	fmt.Println("  Rate (₦95/kWh):   ÷₦95.00")
	fmt.Println("  ----------------------------")
	fmt.Println("  Units:            192.63 kWh")

	// Scenario 4: Multiple DISCOs
	fmt.Println("\n--- Scenario 4: Different Distribution Companies ---")
	fmt.Println("EKEDC (Lagos):     ₦68/kWh  (Residential)")
	fmt.Println("IKEDC (Lagos):     ₦70/kWh  (Residential)")
	fmt.Println("AEDC (Abuja):      ₦65/kWh  (Residential)")
	fmt.Println("PHED (Port Harcourt): ₦72/kWh (Residential)")
	fmt.Println("\nFor ₦5,000 purchase (after deductions ≈ ₦4,575):")
	fmt.Println("  EKEDC: 67.28 kWh")
	fmt.Println("  IKEDC: 65.36 kWh")
	fmt.Println("  AEDC:  70.38 kWh")
	fmt.Println("  PHED:  63.54 kWh")
}

// ExampleWorkflow shows a complete workflow
func ExampleWorkflow(db *gorm.DB) {
	ctx := context.Background()
	repo := NewMeterRepository(db)
	service := NewMeterService(repo)

	fmt.Println("=== Complete Vending Workflow ===\n")

	meterNumber := "04512345678"

	// Step 1: Customer enters meter number on website/app
	fmt.Println("Step 1: Validate meter number")
	validation, err := service.ValidateMeter(ctx, meterNumber)
	if err != nil || !validation.IsValid {
		fmt.Println("❌ Invalid meter number")
		return
	}
	fmt.Printf("✓ Meter valid: %s (%s)\n", validation.CustomerName, validation.Address)

	// Step 2: Display meter details to customer
	fmt.Println("\nStep 2: Display customer information")
	fmt.Printf("  Name:     %s\n", validation.CustomerName)
	fmt.Printf("  Address:  %s\n", validation.Address)
	fmt.Printf("  Tariff:   %s\n", validation.TariffClass)
	fmt.Printf("  DISCO:    %s\n", validation.DiscoCode)

	// Step 3: Check current balance
	fmt.Println("\nStep 3: Check current balance")
	balance, err := service.GetMeterBalance(ctx, meterNumber)
	if err != nil {
		fmt.Println("❌ Could not retrieve balance")
		return
	}
	fmt.Printf("  Current Balance: %.2f kWh\n", balance.CurrentBalance)
	if balance.DebtAmount > 0 {
		fmt.Printf("  ⚠️  Outstanding Debt: ₦%.2f\n", balance.DebtAmount)
	}

	// Step 4: Customer enters amount
	fmt.Println("\nStep 4: Customer enters purchase amount")
	amount := 5000.00
	fmt.Printf("  Amount: ₦%.2f\n", amount)

	// Step 5: Process payment (mock)
	fmt.Println("\nStep 5: Process payment via Paystack")
	fmt.Println("  ✓ Payment successful")

	// Step 6: Purchase units and generate token
	fmt.Println("\nStep 6: Generate token")
	purchase, err := service.PurchaseUnits(ctx, &PurchaseUnitsRequest{
		MeterNumber:     meterNumber,
		Amount:          amount,
		PaymentMethod:   "card",
		PaymentProvider: "Paystack",
		CustomerPhone:   "+2348012345678",
	})
	if err != nil {
		fmt.Printf("❌ Purchase failed: %v\n", err)
		return
	}

	// Step 7: Display receipt
	fmt.Println("\n" + repeat("=", 50))
	fmt.Println("           ELECTRICITY PURCHASE RECEIPT")
	fmt.Println(repeat("=", 50))
	fmt.Printf("Transaction Ref:  %s\n", purchase.TransactionRef)
	fmt.Printf("Date:             %s\n", purchase.TransactionDate.Format("2006-01-02 15:04:05"))
	fmt.Printf("Meter Number:     %s\n", purchase.MeterNumber)
	fmt.Printf("Customer:         %s\n", purchase.CustomerName)
	fmt.Printf("Address:          %s\n", purchase.Address)
	fmt.Println(repeat("─", 50))
	fmt.Printf("Amount Paid:      ₦%.2f\n", purchase.AmountPaid)
	fmt.Printf("VAT (7.5%%):       ₦%.2f\n", purchase.VAT)
	fmt.Printf("Service Charge:   ₦%.2f\n", purchase.ServiceCharge)
	if purchase.DebtRecovered > 0 {
		fmt.Printf("Debt Recovered:   ₦%.2f\n", purchase.DebtRecovered)
	}
	fmt.Printf("Energy Amount:    ₦%.2f\n", purchase.EnergyAmount)
	fmt.Println(repeat("─", 50))
	fmt.Printf("Rate:             ₦%.2f/kWh\n", purchase.TariffRate)
	fmt.Printf("Units Purchased:  %.2f kWh\n", purchase.UnitsPurchased)
	fmt.Println(repeat("=", 50))
	fmt.Printf("\n    TOKEN: %s\n\n", purchase.Token)
	fmt.Println("Enter this token on your meter to recharge")
	fmt.Println(repeat("=", 50))

	// Step 8: Send token via SMS and Email (mock)
	fmt.Println("\nStep 8: Send token to customer")
	fmt.Println("  ✓ SMS sent to +2348012345678")
	fmt.Println("  ✓ Email sent to customer")

	// Step 9: Confirm new balance
	fmt.Println("\nStep 9: Updated balance")
	newBalance, _ := service.GetMeterBalance(ctx, meterNumber)
	fmt.Printf("  Previous: %.2f kWh\n", balance.CurrentBalance)
	fmt.Printf("  Added:    %.2f kWh\n", purchase.UnitsPurchased)
	fmt.Printf("  New:      %.2f kWh\n", newBalance.CurrentBalance)

	fmt.Println("\n✓ Transaction completed successfully!")
}

// Helper function to repeat strings
func repeat(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
