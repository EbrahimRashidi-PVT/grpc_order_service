package payment

import (
	"context"

	"github.com/EbrahimRashidi-PVT/microservices/microservices-proto/golang/payment"
	"github.com/EbrahimRashidi-PVT/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Adapter struct {
	payment payment.PaymentClient
}

func NewAdapter(paymentServiceUrl string) (*Adapter, error) {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	conn, err := grpc.NewClient(paymentServiceUrl, opts...)
	if err != nil {
		return nil, err
	}

	client := payment.NewPaymentClient(conn)

	return &Adapter{payment: client}, nil
}

func (a *Adapter) Charge(order *domain.Order) error {
	_, err := a.payment.Create(context.Background(),
		&payment.CreatePaymentRequest{
			UserId:     order.CustomerID,
			OrderId:    order.ID,
			TotalPrice: TotalPrice(order.OrderItems),
		})

	return err
}

func TotalPrice(items []domain.OrderItem) float32 {
	var totalPrice float32
	for _, item := range items {
		totalPrice += item.UnitPrice * float32(item.Quantity)
	}
	return totalPrice
}
