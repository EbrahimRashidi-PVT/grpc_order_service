package main

import (
	"log"

	"github.com/EbrahimRashidi-PVT/microservices/order/config"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/adapters/db"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/adapters/grpc"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/adapters/payment"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/application/core/api"
)

func main() {
	// 1. Initialize Infrastructure (Driven Adapter)
	dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	paymentAdapter, err := payment.NewAdapter(config.GetPaymentServiceUrl())
	if err != nil {
		log.Fatalf("Failed to initialize payment adapter: %v", err)
	}

	// 2. Initialize Core Business Logic (Domain/Application)
	// We inject the adapters into the application core
	application := api.NewApplication(dbAdapter, paymentAdapter)

	// 3. Initialize Transport Layer (Driving Adapter)
	// We inject the application core into the gRPC adapter
	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())

	// 4. Start the Service
	grpcAdapter.Run()
}
