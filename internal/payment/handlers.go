package payment

import (
	"encoding/json"
	"errors"
	"net/http"
)

type PaymentHandler struct {
	service *PaymentService
}

func NewPaymentHandler(service *PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

func (h *PaymentHandler) createPayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CreatePaymentRequest
	json.NewDecoder(r.Body).Decode(&req)

	res, err := h.service.Save(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAmount):
			w.WriteHeader(http.StatusUnprocessableEntity)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func (h *PaymentHandler) getPayments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ps, err := h.service.FindAll(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]error{
			"error": err,
		})
		return
	}
	json.NewEncoder(w).Encode(ps)
}

func (h *PaymentHandler) getPaymentsByFilter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var filter FindPaymentFilter
	json.NewDecoder(r.Body).Decode(&filter)

	res, err := h.service.repo.FindByFilter(r.Context(), &filter)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(res)
}
