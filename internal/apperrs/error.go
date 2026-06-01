package apperrs

type AppError struct {
	Message    string
	StatusCode int
}

func (ae *AppError) NewAppError(message string, statusCode int) *AppError {
	return &AppError{
		Message:    message,
		StatusCode: statusCode,
	}
}

func (ae *AppError) Error() string {
	return ae.Message
}
