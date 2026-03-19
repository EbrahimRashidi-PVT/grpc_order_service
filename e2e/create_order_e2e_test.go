package e2e

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/EbrahimRashidi-PVT/microservices/order/proto/order"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CreateOrderTestSuite struct {
	suite.Suite
}

func (c *CreateOrderTestSuite) SetupSuite() {
	// docker-compose up is handled externally before tests run.
	// Give the services a few moments to ensure they are fully booted.
	time.Sleep(2 * time.Second)
}

func (c *CreateOrderTestSuite) Test_Should_Create_Order() {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	conn, err := grpc.Dial("localhost:3000", opts...)
	if err != nil {
		log.Fatalf("Failed to connect order service. Err: %v", err)
	}

	defer conn.Close()

	orderClient := order.NewOrderClient(conn)
	createOrderResponse, errCreate := orderClient.Create(context.Background(), &order.CreateOrderRequest{
		UserId: 23,
		OrderItems: []*order.OrderItem{
			{
				ProductCode: "CAM123",
				Quantity:    3,
				UnitPrice:   1.23,
			},
		},
	})
	c.Nil(errCreate)
	if createOrderResponse != nil {
		c.NotEqual(int64(0), createOrderResponse.OrderId)
	}
}

func TestCreateOrderTestSuite(t *testing.T) {
	suite.Run(t, new(CreateOrderTestSuite))
}
