package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/nicolasgmp/payment-api/internal/config"
	"github.com/nicolasgmp/payment-api/internal/infra/persistence/mongodb"
	"github.com/nicolasgmp/payment-api/internal/payment"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	resp := struct {
		Status     string
		HttpStatus int64
	}{
		Status:     "Ok",
		HttpStatus: http.StatusOK,
	}

	json.NewEncoder(w).Encode(resp)
}

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client, err := initDB(cfg)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())

	repo := mongodb.NewMongoDBRepository(client)
	service := payment.NewPaymentService(repo)
	handler := payment.NewPaymentHandler(service)

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      routes(handler),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	return server.ListenAndServe()
}

func routes(handler *payment.PaymentHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	payment.InitRoutes(mux, handler)

	return mux
}

func initDB(cfg *config.Config) (*mongo.Client, error) {
	client, err := mongodb.Connect(cfg.DBUri)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := mongodb.Ping(client, ctx); err != nil {
		client.Disconnect(context.Background())
		return nil, err
	}

	return client, nil
}
