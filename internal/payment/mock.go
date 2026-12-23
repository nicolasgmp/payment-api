package payment

import "time"

var Payments = []Payment{
	{
		ID:          "pay_001",
		Amount:      1050,
		Currency:    "BRL",
		Status:      StatusPending,
		Description: "Payment for order #001",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
	{
		ID:          "pay_002",
		Amount:      25990,
		Currency:    "BRL",
		Status:      StatusApproved,
		Description: "Payment for order #002",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
	{
		ID:          "pay_003",
		Amount:      4999,
		Currency:    "USD",
		Status:      StatusRejected,
		Description: "Payment for order #003",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
	{
		ID:          "pay_004",
		Amount:      15000,
		Currency:    "BRL",
		Status:      StatusPending,
		Description: "Payment for order #004",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
	{
		ID:          "pay_005",
		Amount:      7990,
		Currency:    "BRL",
		Status:      StatusApproved,
		Description: "Payment for order #005",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
}
