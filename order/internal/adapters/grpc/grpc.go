package grpc

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/EbrahimRashidi-PVT/microservices/order/config"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/application/core/domain"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/ports"
	"github.com/EbrahimRashidi-PVT/microservices/order/proto/order" // This will be adjusted based on go mod module path
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// Adapter handles the communication between the external API and the core order logic.
type Adapter struct {
	// core application dependencies
	api  ports.APIPort
	port int

	// forward compatibility support
	order.UnimplementedOrderServer
}

// NewAdapter creates a new gRPC adapter
func NewAdapter(api ports.APIPort, port int) *Adapter {
	return &Adapter{
		api:  api,
		port: port,
	}
}

func (a *Adapter) Run() {
	// 1. Initialize TCP Listener
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", a.port, err)
	}

	// 2. Initialize gRPC Server
	grpcServer := grpc.NewServer()
	order.RegisterOrderServer(grpcServer, a) // Register the gRPC server with the adapter

	// 3. Enable Reflection for development tools (e.g., Postman, grpcurl)
	if config.GetEnv() == "development" {
		reflection.Register(grpcServer)
	}

	log.Printf("Starting gRPC server on port %d...", a.port)

	// 4. Start Serving
	if err := grpcServer.Serve(listen); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

func (a *Adapter) Create(ctx context.Context, request *order.CreateOrderRequest) (*order.CreateOrderResponse, error) {
	var orderItems []domain.OrderItem

	// Convert Protobuf items to Domain items
	for _, item := range request.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: item.ProductCode,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}

	// Initialize domain object and persist via Port
	newOrder := domain.NewOrder(request.UserId, orderItems)
	result, err := a.api.PlaceOrder(newOrder)
	if err != nil {
		return nil, err
	}

	return &order.CreateOrderResponse{OrderId: result.ID}, nil
}
