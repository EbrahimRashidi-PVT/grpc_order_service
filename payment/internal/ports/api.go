package ports

import "github.com/EbrahimRashidi-PVT/microservices/payment/internal/application/core/domain"

type APIPort interface {
	Charge(payment domain.Payment) (domain.Payment, error)
}

type DBPort interface {
	Get(id string) (domain.Payment, error)
	Save(payment *domain.Payment) error
}
