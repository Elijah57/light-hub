# Quick Start Guide - Nigerian Electricity Meter System

This guide will get you up and running with the meter system in 5 minutes.

## Prerequisites

- Go 1.18 or higher
- PostgreSQL 12 or higher
- Git

## 1. Clone and Setup (2 minutes)

```bash
# Navigate to project
cd light-hub

# Install dependencies
go mod tidy

# Verify installation
go build
```

## 2. Database Setup (1 minute)

```bash
# Create database
psql -U postgres
CREATE DATABASE lighthub;
\q
```

## 3. Environment Configuration (1 minute)

Create `.env` file in the project root:

```env
# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=yourpassword
POSTGRES_DB=lighthub

# Meter Configuration
MFK=0123456789ABCDEF0123456789ABCDEF  # 32-character hex string (16 bytes)

# API Configuration
PORT=8080

# Optional
VAT_PERCENT=7.5
SERVICE_CHARGE_PERCENT=1.0
```

## 4. Run the Application (1 minute)

```bash
# Run the server
go run main.go

# You should see:
# Server starting on :8080
```

## 5. Test the API (1 minute)

Open a new terminal and test:

```bash
# Health Check
curl http://localhost:8080/api/v1/meters/health

# Expected response:
# {"status":"healthy","service":"meter-service","timestamp":"2024-01-15T10:30:00Z"}
```

---

## Quick Test - Complete Vending Flow

### Step 1: Register a Test Meter

```bash
curl -X POST http://localhost:8080/api/v1/meters/register \
  -H "Content-Type: application/json" \
  -d '{
    "meter_number": "04512345678",
    "account_number": "2100123456",
    "customer_name": "Test Customer",
    "customer_phone": "+2348012345678",
    "customer_email": "test@example.com",
    "meter_type": "prepaid",
    "tariff_class": "residential",
    "address": "Test Address, Lagos",
    "state": "Lagos",
    "lga": "Ikeja",
    "disco_code": "EKEDC",
    "tariff_rate": 68.00
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Meter registered successfully",
  "data": {
    "meter_number": "04512345678",
    "customer_name": "Test Customer",
    "status": "active",
    "current_balance": 0
  }
}
```

### Step 2: Validate the Meter

```bash
curl -X POST http://localhost:8080/api/v1/meters/validate \
  -H "Content-Type: application/json" \
  -d '{"meter_number": "04512345678"}'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Meter is valid",
  "data": {
    "meter_number": "04512345678",
    "customer_name": "Test Customer",
    "is_valid": true
  }
}
```

### Step 3: Purchase Electricity Units

```bash
curl -X POST http://localhost:8080/api/v1/meters/purchase \
  -H "Content-Type: application/json" \
  -d '{
    "meter_number": "04512345678",
    "amount": 5000.00,
    "payment_method": "card",
    "payment_provider": "Paystack",
    "customer_phone": "+2348012345678"
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Units purchased successfully",
  "data": {
    "transaction_ref": "TXN-20240115103045-12345",
    "meter_number": "04512345678",
    "customer_name": "Test Customer",
    "amount_paid": 5000.00,
    "units_purchased": 67.28,
    "token": "1234-5678-9012-3456-7890",
    "tariff_rate": 68.00,
    "vat": 375.00,
    "service_charge": 50.00,
    "energy_amount": 4575.00,
    "status": "success"
  }
}
```

### Step 4: Check Balance

```bash
curl http://localhost:8080/api/v1/meters/04512345678/balance
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Balance retrieved successfully",
  "data": {
    "meter_number": "04512345678",
    "customer_name": "Test Customer",
    "current_balance": 67.28,
    "status": "active"
  }
}
```

### Step 5: Get Transaction History

```bash
curl http://localhost:8080/api/v1/meters/04512345678/transactions
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Transaction history retrieved successfully",
  "data": {
    "transactions": [
      {
        "transaction_ref": "TXN-20240115103045-12345",
        "amount_paid": 5000.00,
        "units_purchased": 67.28,
        "token": "1234-5678-9012-3456-7890",
        "status": "success"
      }
    ],
    "total": 1
  }
}
```

---

## Common Endpoints Cheat Sheet

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/meters/register` | Register new meter |
| `POST` | `/api/v1/meters/validate` | Validate meter |
| `GET` | `/api/v1/meters/{number}` | Get meter details |
| `GET` | `/api/v1/meters/{number}/balance` | Check balance |
| `POST` | `/api/v1/meters/purchase` | Buy electricity |
| `GET` | `/api/v1/meters/{number}/transactions` | Transaction history |
| `GET` | `/api/v1/meters/search?q=query` | Search meters |
| `PUT` | `/api/v1/meters/{number}/status` | Update status |
| `GET` | `/api/v1/meters/health` | Health check |

---

## Test Data

### Sample Meter Numbers
- `04512345678` - EKEDC Residential
- `04512345679` - EKEDC Commercial  
- `04587654321` - IKEDC Residential

### Tariff Rates (Nigerian Context)
- Residential: ₦65 - ₦90 per kWh
- Commercial: ₦90 - ₦120 per kWh
- Industrial: ₦100 - ₦150 per kWh

### Distribution Companies (DISCOs)
- `EKEDC` - Eko Electricity (Lagos)
- `IKEDC` - Ikeja Electric (Lagos)
- `AEDC` - Abuja Electricity
- `PHED` - Port Harcourt Electricity

---

## Understanding the Purchase Calculation

For a ₦5,000 purchase:

```
Gross Amount:           ₦5,000.00
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Deductions:
  VAT (7.5%):          -₦375.00
  Service Charge (1%): -₦50.00
  Debt Recovery:       -₦0.00
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Energy Amount:          ₦4,575.00

÷ Tariff Rate (₦68/kWh)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Units Purchased:        67.28 kWh
```

---

## Troubleshooting

### Issue: "Connection refused"
**Solution:** Check if PostgreSQL is running
```bash
sudo systemctl status postgresql
sudo systemctl start postgresql
```

### Issue: "Database does not exist"
**Solution:** Create the database
```bash
psql -U postgres -c "CREATE DATABASE lighthub;"
```

### Issue: "Meter not found"
**Solution:** Register the meter first using the register endpoint

### Issue: "Insufficient amount after deductions"
**Solution:** Increase purchase amount (minimum ₦500 recommended)

### Issue: Port 8080 already in use
**Solution:** Change port in .env or kill the process
```bash
lsof -ti:8080 | xargs kill -9
```

---

## Next Steps

1. **Read the Full Documentation**
   - See `internal/meter/README.md` for complete API reference
   - See `METER_SYSTEM_SUMMARY.md` for implementation details

2. **Integrate Payment Gateway**
   - Add Paystack/Flutterwave integration
   - Implement webhook handlers

3. **Add Authentication**
   - Implement JWT middleware
   - Add user roles and permissions

4. **Setup Notifications**
   - SMS integration for token delivery
   - Email notifications for transactions

5. **Deploy to Production**
   - Setup proper database
   - Configure environment variables
   - Add monitoring and logging

---

## Postman Collection

Import this collection to test all endpoints easily:

```json
{
  "info": {
    "name": "LightHub Meter API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Register Meter",
      "request": {
        "method": "POST",
        "url": "http://localhost:8080/api/v1/meters/register",
        "body": {
          "mode": "raw",
          "raw": "{\n  \"meter_number\": \"04512345678\",\n  \"account_number\": \"2100123456\",\n  \"customer_name\": \"Test Customer\",\n  \"customer_phone\": \"+2348012345678\",\n  \"meter_type\": \"prepaid\",\n  \"tariff_class\": \"residential\",\n  \"address\": \"Test Address\",\n  \"state\": \"Lagos\",\n  \"lga\": \"Ikeja\",\n  \"disco_code\": \"EKEDC\",\n  \"tariff_rate\": 68.00\n}"
        }
      }
    },
    {
      "name": "Purchase Units",
      "request": {
        "method": "POST",
        "url": "http://localhost:8080/api/v1/meters/purchase",
        "body": {
          "mode": "raw",
          "raw": "{\n  \"meter_number\": \"04512345678\",\n  \"amount\": 5000.00,\n  \"payment_method\": \"card\"\n}"
        }
      }
    }
  ]
}
```

---

## Support

- **Documentation**: `internal/meter/README.md`
- **Implementation Guide**: `METER_SYSTEM_SUMMARY.md`
- **Issues**: Check diagnostics with `go build`

---

## Success! 🎉

You now have a fully functional Nigerian electricity meter system running locally.

**What you can do:**
- ✅ Register meters
- ✅ Purchase electricity units
- ✅ Generate tokens
- ✅ Track transactions
- ✅ Check balances
- ✅ Manage meter status

**Time to completion:** ~5 minutes

Ready to build the future of electricity distribution in Nigeria! ⚡