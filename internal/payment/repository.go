package payment

import "context"

type PaymentRepository interface {
	Save(ctx context.Context, payment *Payment) error
	FindAll(ctx context.Context) ([]Payment, error)
	FindByFilter(ctx context.Context, filter *FindPaymentFilter) ([]Payment, error)
	// Update(payment *Payment) error
	// Delete(id string) error
}
