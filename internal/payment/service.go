package payment

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type PaymentService struct {
	repo PaymentRepository
}

func NewPaymentService(repo PaymentRepository) *PaymentService {
	return &PaymentService{repo: repo}
}

func (s *PaymentService) Save(ctx context.Context, req *CreatePaymentRequest) (*CreatePaymentResponse, error) {
	if req.Amount < 0 {
		return nil, ErrInvalidAmount
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	now := time.Now()

	payment := &Payment{
		ID:          bson.NewObjectID().Hex(),
		Amount:      req.Amount,
		Currency:    req.Currency,
		Status:      StatusPending,
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Save(ctx, payment); err != nil {
		return nil, err
	}

	return toResponse(payment), nil
}

func (s *PaymentService) FindAll(ctx context.Context) ([]Payment, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	ps, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return ps, nil
}

func (s *PaymentService) FindByFilter(ctx context.Context, filter *FindPaymentFilter) ([]Payment, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	ps, err := s.repo.FindByFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	return ps, nil
}

func toResponse(p *Payment) *CreatePaymentResponse {
	return &CreatePaymentResponse{
		ID:          p.ID,
		Amount:      p.Amount,
		Currency:    p.Currency,
		Status:      p.Status,
		Description: p.Description,
		CreatedAt:   p.CreatedAt,
	}
}
