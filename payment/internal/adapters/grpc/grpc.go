package grpc

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/EbrahimRashidi-PVT/microservices/microservices-proto/golang/payment"
	"github.com/EbrahimRashidi-PVT/microservices/payment/config"
	"github.com/EbrahimRashidi-PVT/microservices/payment/internal/application/core/domain"
	"github.com/EbrahimRashidi-PVT/microservices/payment/internal/ports"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Adapter struct {
	api  ports.APIPort
	port int
	payment.UnimplementedPaymentServer
}

func NewAdapter(api ports.APIPort, port int) *Adapter {
	return &Adapter{
		api:  api,
		port: port,
	}
}

func (a *Adapter) Run() {
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", a.port, err)
	}

	grpcServer := grpc.NewServer()
	payment.RegisterPaymentServer(grpcServer, a)

	if config.GetEnv() == "development" {
		reflection.Register(grpcServer)
	}

	log.Printf("Starting Payment gRPC server on port %d...", a.port)

	if err := grpcServer.Serve(listen); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

func (a *Adapter) Create(ctx context.Context, request *payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	newPayment := domain.NewPayment(request.UserId, request.OrderId, request.TotalPrice)

	_, err := a.api.Charge(newPayment)
	if err != nil {
		// You could return a structured gRPC error here like we did in the order service
		return &payment.CreatePaymentResponse{Success: false}, err
	}

	return &payment.CreatePaymentResponse{Success: true}, nil
}
