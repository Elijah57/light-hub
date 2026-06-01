# Nigerian Electricity Meter Management System

This is a comprehensive electricity meter management system that mirrors the Nigerian prepaid electricity meter context (EKEDC, IKEDC, AEDC, etc.). The system handles meter registration, electricity unit purchases (vending), token generation, and transaction tracking.

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Models](#models)
- [API Endpoints](#api-endpoints)
- [Usage Examples](#usage-examples)
- [Token Generation](#token-generation)
- [Nigerian Context](#nigerian-context)

## Features

### Core Features
- **Meter Registration**: Register new prepaid/postpaid electricity meters
- **Meter Validation**: Validate meter numbers before transactions
- **Unit Purchase (Vending)**: Purchase electricity units with automatic token generation
- **Balance Tracking**: Real-time balance monitoring for prepaid meters
- **Transaction History**: Complete audit trail of all transactions
- **Debt Management**: Automatic debt recovery from purchases
- **Tariff Management**: Support for multiple tariff classes
- **Token Generation**: STS (Standard Transfer Specification) compliant tokens
- **Status Management**: Control meter status (active, inactive, suspended, disconnected)
- **Statistics & Reporting**: Comprehensive meter usage statistics

### Nigerian-Specific Features
- Multiple Distribution Companies (DISCOs) support
- VAT calculation (7.5% Nigerian VAT)
- Service charge deduction
- Debt recovery mechanism
- Support for different tariff classes (Residential, Commercial, Industrial, etc.)
- LGA and State tracking
- Multiple payment methods (Card, Transfer, USSD, POS, etc.)

## Architecture

The system follows a layered architecture:

```
├── models/          # Data models (Meter, Transaction)
├── dto.go          # Data Transfer Objects (Request/Response structures)
├── repo.go         # Repository layer (Database operations)
├── service.go      # Service layer (Business logic)
├── handler.go      # HTTP handlers (API endpoints)
└── routes.go       # Route definitions
```

## Models

### Meter Model

```go
type Meter struct {
    MeterNumber         string      // Unique meter identifier
    AccountNumber       string      // Customer account number
    CustomerName        string      // Customer full name
    CustomerPhone       string      // Contact phone
    CustomerEmail       string      // Contact email
    MeterType           MeterType   // prepaid/postpaid
    Status              MeterStatus // active/inactive/suspended/disconnected
    TariffClass         TariffClass // residential/commercial/industrial
    Address             string      // Installation address
    State               string      // Nigerian state
    LGA                 string      // Local Government Area
    DiscoCode           string      // Distribution Company (EKEDC, IKEDC, etc.)
    CurrentBalance      float64     // Current units (kWh)
    TotalUnitsPurchased float64     // Lifetime units purchased
    TotalAmountSpent    float64     // Lifetime amount spent
    DebtAmount          float64     // Outstanding debt
    TIDCounter          int64       // Token ID counter (for STS)
    TariffRate          float64     // Rate per kWh (Naira)
    VATPercent          float64     // VAT percentage (default 7.5%)
    LastVendDate        *time.Time  // Last purchase date
}
```

### Transaction Model

```go
type Transaction struct {
    TransactionRef   string            // Unique transaction reference
    MeterNumber      string            // Associated meter
    AccountNumber    string            // Customer account
    Type             TransactionType   // vend/service_charge/debt_recovery
    Status           TransactionStatus // pending/success/failed
    AmountPaid       float64           // Total amount paid
    UnitsPurchased   float64           // kWh purchased
    TariffRate       float64           // Rate at purchase time
    VAT              float64           // VAT amount
    ServiceCharge    float64           // Service charge
    DebtRecovered    float64           // Debt deducted
    EnergyAmount     float64           // Amount used for energy
    Token            string            // Generated STS token
    TID              int64             // Token ID
    PaymentMethod    PaymentMethod     // card/transfer/ussd/pos
    PaymentProvider  string            // Paystack, Flutterwave, etc.
}
```

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Meter Management

#### 1. Register New Meter
**POST** `/meters/register`

Register a new electricity meter in the system.

**Request Body:**
```json
{
  "meter_number": "04512345678",
  "account_number": "2100123456",
  "customer_name": "John Doe",
  "customer_phone": "+2348012345678",
  "customer_email": "john.doe@example.com",
  "meter_type": "prepaid",
  "tariff_class": "residential",
  "address": "15 Lagos Street, Ikeja",
  "state": "Lagos",
  "lga": "Ikeja",
  "disco_code": "EKEDC",
  "tariff_rate": 68.00
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "Meter registered successfully",
  "data": {
    "meter_number": "04512345678",
    "account_number": "2100123456",
    "customer_name": "John Doe",
    "status": "active",
    "current_balance": 0,
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

#### 2. Get Meter Details
**GET** `/meters/{meter_number}`

Retrieve complete details for a specific meter.

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Meter details retrieved successfully",
  "data": {
    "meter_number": "04512345678",
    "account_number": "2100123456",
    "customer_name": "John Doe",
    "customer_phone": "+2348012345678",
    "meter_type": "prepaid",
    "status": "active",
    "tariff_class": "residential",
    "address": "15 Lagos Street, Ikeja",
    "state": "Lagos",
    "disco_code": "EKEDC",
    "current_balance": 125.50,
    "total_units_purchased": 500.00,
    "total_amount_spent": 34000.00,
    "debt_amount": 0,
    "tariff_rate": 68.00,
    "last_vend_date": "2024-01-15T10:30:00Z"
  }
}
```

#### 3. Get Meter Balance
**GET** `/meters/{meter_number}/balance`

Get the current balance for a prepaid meter.

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Balance retrieved successfully",
  "data": {
    "meter_number": "04512345678",
    "customer_name": "John Doe",
    "account_number": "2100123456",
    "current_balance": 125.50,
    "debt_amount": 0,
    "status": "active",
    "tariff_rate": 68.00,
    "last_vend_date": "2024-01-15T10:30:00Z"
  }
}
```

#### 4. Validate Meter
**POST** `/meters/validate`

Validate a meter number before performing transactions.

**Request Body:**
```json
{
  "meter_number": "04512345678"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Meter is valid",
  "data": {
    "meter_number": "04512345678",
    "account_number": "2100123456",
    "customer_name": "John Doe",
    "address": "15 Lagos Street, Ikeja",
    "meter_type": "prepaid",
    "tariff_class": "residential",
    "status": "active",
    "disco_code": "EKEDC",
    "is_valid": true,
    "message": "Meter is valid"
  }
}
```

#### 5. Update Meter Status
**PUT** `/meters/{meter_number}/status`

Update the operational status of a meter.

**Request Body:**
```json
{
  "status": "suspended",
  "reason": "Non-payment of outstanding bills"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Meter status updated successfully"
}
```

#### 6. Update Meter Tariff
**PUT** `/meters/{meter_number}/tariff`

Update the tariff rate and class for a meter.

**Request Body:**
```json
{
  "tariff_rate": 75.00,
  "tariff_class": "commercial"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Tariff updated successfully"
}
```

#### 7. Search Meters
**GET** `/meters/search?q={query}&limit=20&offset=0`

Search for meters by meter number, account number, or customer name.

**Query Parameters:**
- `q` (required): Search query
- `limit` (optional): Number of results (default: 20)
- `offset` (optional): Pagination offset (default: 0)

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Search completed successfully",
  "data": [
    {
      "meter_number": "04512345678",
      "account_number": "2100123456",
      "customer_name": "John Doe",
      "status": "active",
      "current_balance": 125.50
    }
  ]
}
```

#### 8. Generate Meter Number
**GET** `/meters/generate-number`

Generate a new unique meter number.

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Meter number generated successfully",
  "data": {
    "meter_number": "2401150001234"
  }
}
```

### Purchase & Vending

#### 9. Purchase Electricity Units
**POST** `/meters/purchase`

Purchase electricity units and generate a token.

**Request Body:**
```json
{
  "meter_number": "04512345678",
  "amount": 5000.00,
  "payment_method": "card",
  "payment_provider": "Paystack",
  "customer_phone": "+2348012345678",
  "customer_email": "john.doe@example.com"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Units purchased successfully",
  "data": {
    "transaction_ref": "TXN-20240115103045-12345",
    "meter_number": "04512345678",
    "customer_name": "John Doe",
    "account_number": "2100123456",
    "amount_paid": 5000.00,
    "units_purchased": 67.24,
    "token": "1234-5678-9012-3456-7890",
    "tariff_rate": 68.00,
    "vat": 375.00,
    "service_charge": 50.00,
    "debt_recovered": 0.00,
    "energy_amount": 4575.00,
    "status": "success",
    "transaction_date": "2024-01-15T10:30:45Z",
    "disco_code": "EKEDC",
    "address": "15 Lagos Street, Ikeja"
  }
}
```

**Calculation Breakdown:**
```
Amount Paid:        ₦5,000.00
VAT (7.5%):        -₦375.00
Service Charge:    -₦50.00
Debt Recovery:     -₦0.00
----------------------------
Energy Amount:      ₦4,575.00
÷ Tariff Rate:      ₦68.00/kWh
----------------------------
Units Purchased:    67.24 kWh
```

#### 10. Recharge with Token
**POST** `/meters/recharge`

Apply a previously purchased token to a meter.

**Request Body:**
```json
{
  "meter_number": "04512345678",
  "token": "1234-5678-9012-3456-7890"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Token applied successfully",
  "data": {
    "meter_number": "04512345678",
    "customer_name": "John Doe",
    "units_added": 67.24,
    "previous_balance": 125.50,
    "new_balance": 192.74,
    "status": "success",
    "message": "Token applied successfully",
    "transaction_ref": "TXN-20240115103045-12345",
    "token_applied_at": "2024-01-15T10:35:00Z"
  }
}
```

### Transactions

#### 11. Get Transaction History
**GET** `/meters/{meter_number}/transactions?limit=20&offset=0&start_date=2024-01-01&end_date=2024-01-31&status=success`

Retrieve transaction history for a specific meter.

**Query Parameters:**
- `limit` (optional): Number of results (default: 20, max: 100)
- `offset` (optional): Pagination offset (default: 0)
- `start_date` (optional): Start date (format: YYYY-MM-DD)
- `end_date` (optional): End date (format: YYYY-MM-DD)
- `status` (optional): Filter by status (success/pending/failed)

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Transaction history retrieved successfully",
  "data": {
    "transactions": [
      {
        "transaction_ref": "TXN-20240115103045-12345",
        "meter_number": "04512345678",
        "account_number": "2100123456",
        "customer_name": "John Doe",
        "type": "vend",
        "status": "success",
        "amount_paid": 5000.00,
        "units_purchased": 67.24,
        "token": "1234-5678-9012-3456-7890",
        "tariff_rate": 68.00,
        "vat": 375.00,
        "service_charge": 50.00,
        "payment_method": "card",
        "created_at": "2024-01-15T10:30:45Z",
        "paid_at": "2024-01-15T10:30:45Z"
      }
    ],
    "total": 1,
    "limit": 20,
    "offset": 0
  }
}
```

#### 12. Get Transaction by Reference
**GET** `/transactions/{transaction_ref}`

Retrieve a specific transaction by its reference number.

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Transaction retrieved successfully",
  "data": {
    "transaction_ref": "TXN-20240115103045-12345",
    "meter_number": "04512345678",
    "account_number": "2100123456",
    "customer_name": "John Doe",
    "type": "vend",
    "status": "success",
    "amount_paid": 5000.00,
    "units_purchased": 67.24,
    "token": "1234-5678-9012-3456-7890",
    "tariff_rate": 68.00,
    "vat": 375.00,
    "service_charge": 50.00,
    "debt_recovered": 0.00,
    "energy_amount": 4575.00,
    "payment_method": "card",
    "payment_reference": "PAY-123456",
    "disco_code": "EKEDC",
    "created_at": "2024-01-15T10:30:45Z",
    "paid_at": "2024-01-15T10:30:45Z",
    "processed_at": "2024-01-15T10:30:45Z"
  }
}
```

#### 13. Get Meter Statistics
**GET** `/meters/{meter_number}/statistics`

Get comprehensive statistics for a meter.

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Statistics retrieved successfully",
  "data": {
    "meter_number": "04512345678",
    "total_transactions": 25,
    "total_units_purchased": 500.00,
    "total_amount_spent": 34000.00,
    "average_vend_amount": 1360.00,
    "last_vend_date": "2024-01-15T10:30:45Z",
    "current_balance": 125.50,
    "debt_amount": 0.00
  }
}
```

### Health Check

#### 14. Health Check
**GET** `/meters/health`

Check if the meter service is running.

**Response:** `200 OK`
```json
{
  "status": "healthy",
  "service": "meter-service",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## Usage Examples

### Example 1: Complete Vending Flow

```bash
# 1. Validate meter
curl -X POST http://localhost:8080/api/v1/meters/validate \
  -H "Content-Type: application/json" \
  -d '{
    "meter_number": "04512345678"
  }'

# 2. Purchase units
curl -X POST http://localhost:8080/api/v1/meters/purchase \
  -H "Content-Type: application/json" \
  -d '{
    "meter_number": "04512345678",
    "amount": 5000.00,
    "payment_method": "card",
    "payment_provider": "Paystack",
    "customer_phone": "+2348012345678"
  }'

# Response includes token: "1234-5678-9012-3456-7890"

# 3. Check balance
curl -X GET http://localhost:8080/api/v1/meters/04512345678/balance
```

### Example 2: Register New Meter

```bash
curl -X POST http://localhost:8080/api/v1/meters/register \
  -H "Content-Type: application/json" \
  -d '{
    "meter_number": "04512345678",
    "account_number": "2100123456",
    "customer_name": "John Doe",
    "customer_phone": "+2348012345678",
    "customer_email": "john.doe@example.com",
    "meter_type": "prepaid",
    "tariff_class": "residential",
    "address": "15 Lagos Street, Ikeja",
    "state": "Lagos",
    "lga": "Ikeja",
    "disco_code": "EKEDC",
    "tariff_rate": 68.00
  }'
```

### Example 3: Get Transaction History

```bash
# Get all transactions for a meter
curl -X GET "http://localhost:8080/api/v1/meters/04512345678/transactions?limit=50&offset=0"

# Get transactions within a date range
curl -X GET "http://localhost:8080/api/v1/meters/04512345678/transactions?start_date=2024-01-01&end_date=2024-01-31"

# Get only successful transactions
curl -X GET "http://localhost:8080/api/v1/meters/04512345678/transactions?status=success"
```

## Token Generation

The system generates STS (Standard Transfer Specification) compliant tokens for prepaid meters. The token encoding process includes:

1. **Unit Encoding**: Convert purchased units to integer format
2. **TID (Token ID)**: Unique incremental counter per meter
3. **Random Value**: Security component
4. **CRC24**: Checksum for validation
5. **Encryption**: Meter-specific key derivation

### Token Format
```
Format: XXXX-XXXX-XXXX-XXXX-XXXX (20 digits in groups of 4)
Example: 1234-5678-9012-3456-7890
```

The customer enters this token into their physical meter to credit units.

## Nigerian Context

### Distribution Companies (DISCOs)

The system supports all major Nigerian electricity distribution companies:

- **EKEDC** - Eko Electricity Distribution Company (Lagos)
- **IKEDC** - Ikeja Electric (Lagos)
- **AEDC** - Abuja Electricity Distribution Company
- **PHED** - Port Harcourt Electricity Distribution Company
- **EEDC** - Enugu Electricity Distribution Company
- **IBEDC** - Ibadan Electricity Distribution Company
- **JEDC** - Jos Electricity Distribution Company
- **KEDCO** - Kano Electricity Distribution Company
- **KAEDCO** - Kaduna Electricity Distribution Company
- **BEDC** - Benin Electricity Distribution Company
- **YEDC** - Yola Electricity Distribution Company

### Tariff Classes

1. **Residential (R)**: 
   - R1: Single Phase (max 5kW)
   - R2: Three Phase (above 5kW)
   - R3: Maximum Demand

2. **Commercial (C)**:
   - C1: Small commercial (shops, offices)
   - C2: Medium commercial
   - C3: Large commercial

3. **Industrial (D)**:
   - D1: Small industries
   - D2: Medium industries
   - D3: Large industries

4. **Special (A)**:
   - Street lighting, agriculture, etc.

5. **Government (G)**:
   - Government facilities

### Typical Tariff Rates (as of 2024)

- **Residential**: ₦68 - ₦90 per kWh
- **Commercial**: ₦90 - ₦120 per kWh
- **Industrial**: ₦100 - ₦150 per kWh

*Note: Rates vary by DISCO and are subject to NERC approval*

### Payment Breakdown

For a ₦5,000 purchase:
```
Gross Amount:           ₦5,000.00
-----------------------------------
VAT (7.5%):            -₦375.00
Service Charge (1%):   -₦50.00
Debt Recovery (if any):-₦0.00
-----------------------------------
Net Energy Amount:      ₦4,575.00

At ₦68/kWh → 67.24 kWh
```

### Debt Recovery

The system automatically deducts outstanding debt from new purchases:
- Maximum 50% of purchase amount can be used for debt
- Remaining amount is used for energy purchase
- Customer is notified of debt deduction

## Error Codes

| Code | Message | Description |
|------|---------|-------------|
| 400 | Bad Request | Invalid request format or missing required fields |
| 404 | Not Found | Meter or transaction not found |
| 409 | Conflict | Meter already exists |
| 422 | Validation Error | Request validation failed |
| 500 | Internal Server Error | Server-side error occurred |

## Error Response Format

```json
{
  "error": "Meter not found",
  "message": "The specified meter number does not exist in the system",
  "code": "METER_NOT_FOUND"
}
```

## Best Practices

1. **Always validate meters** before accepting payments
2. **Store transaction references** for reconciliation
3. **Implement proper error handling** for payment failures
4. **Send tokens via multiple channels** (SMS, email, app)
5. **Log all transactions** for audit purposes
6. **Handle concurrent purchases** properly to avoid TID conflicts
7. **Implement rate limiting** to prevent abuse
8. **Secure API endpoints** with authentication/authorization
9. **Monitor failed transactions** for potential issues
10. **Regular reconciliation** with payment providers

## Database Migrations

Ensure the following tables are created:

```sql
-- meters table
-- transactions table
```

The system uses GORM for auto-migration. Models will be automatically migrated when the application starts.

## Environment Variables

Required environment variables:

```env
# Database
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=yourpassword
POSTGRES_DB=lighthub

# Meter Configuration
MFK=your_manufacturer_key_here  # 16-byte hex string for token encryption

# VAT Configuration (optional)
VAT_PERCENT=7.5

# Service Charge (optional)
SERVICE_CHARGE_PERCENT=1.0
```

## Testing

### Test Meter Numbers

For development/testing, use these sample meter numbers:

```
04512345678  # EKEDC Residential
04512345679  # EKEDC Commercial
04587654321  # IKEDC Residential
```

### Test Scenarios

1. **Successful Purchase**: Valid meter, sufficient amount
2. **Debt Recovery**: Meter with outstanding debt
3. **Insufficient Amount**: Amount too low after deductions
4. **Inactive Meter**: Attempt to vend on suspended meter
5. **Invalid Meter**: Non-existent meter number

## Support

For issues or questions:
- Email: support@lighthub.com
- Documentation: https://docs.lighthub.com
- API Status: https://status.lighthub.com

## License

Copyright © 2024 LightHub. All rights reserved.