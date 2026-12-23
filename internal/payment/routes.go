package payment

import (
	"net/http"
)

func InitRoutes(mux *http.ServeMux, handler *PaymentHandler) {
	mux.HandleFunc("POST /payments", handler.createPayment)
	mux.HandleFunc("GET /payments", handler.getPayments)
	mux.HandleFunc("POST /payments/filter", handler.getPaymentsByFilter)
}
