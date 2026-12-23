package payment

import "errors"

var (
	ErrInvalidAmount       = errors.New("payment amount must be greater than zero")
	ErrUnsupportedCurrency = errors.New("unsupported currency")
	ErrPaymentNotFound     = errors.New("payment not found")
)
