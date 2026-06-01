package logger

import (

	// "time"
	"go.uber.org/zap"
)

// LogWithContext logs a message with context fields
func LogWithContext(level LogLevel, message string, ctx ContextFields, extra ...map[string]interface{}) {
	if globalLogger == nil {
		return
	}

	// Create fields
	fields := []zap.Field{
		zap.String("service", "routag-backend-api"),
		// zap.Time("timestamp", time.Now()),
	}

	// Add context fields if they are not empty
	if ctx.UserRole != "" {
		fields = append(fields, zap.String("user_role", ctx.UserRole))
	}
	if ctx.AccountID != "" {
		fields = append(fields, zap.String("account_id", ctx.AccountID))
	}
	if ctx.TransactionID != "" {
		fields = append(fields, zap.String("transaction_id", ctx.TransactionID))
	}
	if ctx.RequestID != "" {
		fields = append(fields, zap.String("request_id", ctx.RequestID))
	}
	if ctx.Route != "" {
		fields = append(fields, zap.String("route", ctx.Route))
	}
	if ctx.IPAddress != "" {
		fields = append(fields, zap.String("ip_address", ctx.IPAddress))
	}
	if ctx.Action != "" {
		fields = append(fields, zap.String("action", ctx.Action))
	}
	if ctx.Duration > 0 {
		fields = append(fields, zap.Duration("duration_ms", ctx.Duration))
	}
	if ctx.StatusCode > 0 {
		fields = append(fields, zap.Int("status_code", ctx.StatusCode))
	}
	if ctx.ErrorDetail != "" {
		fields = append(fields, zap.String("error_detail", ctx.ErrorDetail))
	}

	// Add extra fields
	for _, extraFields := range extra {
		for key, value := range extraFields {
			fields = append(fields, zap.Any(key, value))
		}
	}

	// Mask sensitive data in the message
	message = maskSensitiveData(message)

	// Log with appropriate level
	switch level {
	case DEBUG:
		globalLogger.logger.Debug(message, fields...)
	case INFO:
		globalLogger.logger.Info(message, fields...)
	case WARNING:
		globalLogger.logger.Warn(message, fields...)
	case ERROR:
		globalLogger.logger.Error(message, fields...)
	case FATAL:
		globalLogger.logger.Fatal(message, fields...)
	default:
		globalLogger.logger.Info(message, fields...)
	}
}

// Shorthand logging methods
func Debug(message string, extra ...map[string]interface{}) {
	LogWithContext(DEBUG, message, ContextFields{}, extra...)
}

func Info(message string, extra ...map[string]interface{}) {
	LogWithContext(INFO, message, ContextFields{}, extra...)
}

func Warning(message string, extra ...map[string]interface{}) {
	LogWithContext(WARNING, message, ContextFields{}, extra...)
}

func Error(message string, err error, extra ...map[string]interface{}) {
	errorDetail := ""
	if err != nil {
		errorDetail = err.Error()
	}

	ctx := ContextFields{
		ErrorDetail: errorDetail,
	}

	LogWithContext(ERROR, message, ctx, extra...)
}

func Fatal(message string, err error, extra ...map[string]interface{}) {
	errorDetail := ""
	if err != nil {
		errorDetail = err.Error()
	}

	ctx := ContextFields{
		ErrorDetail: errorDetail,
	}

	LogWithContext(FATAL, message, ctx, extra...)
}

// Transaction logs a transaction with details
func Transaction(message string, transactionID string, userID string, accountID string, amount float64, status string, extra ...map[string]interface{}) {
	ctx := ContextFields{
		UserRole:      userID,
		AccountID:     accountID,
		TransactionID: transactionID,
		Action:        "transaction",
	}

	transactionInfo := map[string]interface{}{
		"amount": amount,
		"status": status,
	}

	allExtra := append([]map[string]interface{}{transactionInfo}, extra...)
	LogWithContext(INFO, message, ctx, allExtra...)
}

// Close flushes any buffered log entries
func Close() {
	if globalLogger != nil {
		_ = globalLogger.logger.Sync()
	}
}
