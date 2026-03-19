package ports

import "github.com/EbrahimRashidi-PVT/microservices/order/internal/application/core/domain"

type APIPort interface {
	PlaceOrder(order domain.Order) (domain.Order, error)
}

type DBPort interface {
	Get(id string) (domain.Order, error)
	Save(order *domain.Order) error
}

type PaymentPort interface {
	Charge(order *domain.Order) error
}
