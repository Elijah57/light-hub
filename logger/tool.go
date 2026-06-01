package logger

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// maskSensitiveData masks sensitive information in the logs
func maskSensitiveData(data string) string {
	patterns := map[string]string{
		// Match credit card numbers (simple pattern)
		`(\d{4})\d{8,12}(\d{4})`: "$1********$2",
		// Match API keys, tokens, etc.
		`(token|api[-_]?key|secret)([=:]\s*["']?)([A-Za-z0-9_\-\.]{8,})`: "$1$2********",
		// Match account numbers
		`(acc(oun)?t[-_]?(num(ber)?)?)[=:]\s*["']?(\d{4,})`: "$1=****$5",
		// Match phone numbers
		`(\+\d{1,3})\d{6,10}`: "$1******",
	}

	for pattern, replacement := range patterns {
		data = strings.Replace(data, pattern, replacement, -1)
	}
	return data
}

// FiberMiddleware returns a Fiber middleware for request logging
func FiberMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Start timer
		start := time.Now()

		// Generate request ID if not present
		requestID := c.Get(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.New().String()
			c.Set(RequestIDHeader, requestID)
		}

		// Store request ID in context
		c.Locals("requestID", requestID)

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Log request
		path := c.Path()
		status := c.Response().StatusCode()
		method := c.Method()
		ip := AuthService.GetIpAddress(c)

		// Determine log level based on status code
		level := INFO
		if status >= 400 && status < 500 {
			level = WARNING
		} else if status >= 500 {
			level = ERROR
		}

		// Log request with context
		ctx := ContextFields{
			RequestID:  requestID,
			Route:      fmt.Sprintf("%s %s", method, path),
			IPAddress:  ip,
			Duration:   duration,
			StatusCode: status,
		}

		// Try to get user claims from context if authenticated
		if claims, ok := RequestClaims(c); ok {
			ctx.UserRole = claims.ProfileType
			ctx.AccountID = claims.AccountID.String()
		}

		// Add request details
		requestDetails := map[string]interface{}{
			// "method":      method,
			// "path":        path,
			"query_params": maskSensitiveData(string(c.Request().URI().QueryString())),
			"user_agent":   c.Get("User-Agent"),
		}

		// Include error if present
		errorDetail := ""
		if err != nil {
			errorDetail = err.Error()
			ctx.ErrorDetail = errorDetail
		}

		message := fmt.Sprintf("Route:  %s %s - %d", method, path, status)
		LogWithContext(level, message, ctx, requestDetails)

		return err
	}
}
