package apperrs

import "errors"

var ErrMfkNotSet = errors.New("manufacturer key not set")
var ErrMfkInvalidKey = errors.New("invalid manufacturer key - not hex")
var ErrMfkInvalidLength = errors.New("invalid manufacturer key byte length")
