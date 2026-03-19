package db

import (
	"fmt"

	"github.com/EbrahimRashidi-PVT/microservices/order/internal/application/core/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Order represents the database schema for an order.
type Order struct {
	gorm.Model // Adds metadata: ID, CreatedAt, UpdatedAt, DeletedAt
	CustomerID int64
	Status     string
	OrderItems []OrderItem `gorm:"foreignKey:OrderID"` // One-to-Many relationship
}

// OrderItem represents the database schema for individual items in an order.
type OrderItem struct {
	gorm.Model
	ProductCode string
	UnitPrice   float32
	Quantity    int32
	OrderID     uint // Back reference to the Order model
}

type Adapter struct {
	db *gorm.DB
}

// NewAdapter creates a new instance of the database adapter and handles migration.
func NewAdapter(dataSourceURL string) (*Adapter, error) {
	// 1. Open the connection to MySQL
	db, err := gorm.Open(mysql.Open(dataSourceURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("db connection error: %v", err)
	}

	// 2. Automatically create or update table structures
	err = db.AutoMigrate(&Order{}, &OrderItem{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	// 3. Return the initialized adapter
	return &Adapter{db: db}, nil
}

// Get retrieves an order from the database and maps it to the domain model.
func (a Adapter) Get(id string) (domain.Order, error) {
	var orderEntity Order
	res := a.db.Preload("OrderItems").First(&orderEntity, id)
	if res.Error != nil {
		return domain.Order{}, res.Error
	}

	var orderItems []domain.OrderItem
	for _, item := range orderEntity.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: item.ProductCode,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}

	return domain.Order{
		ID:         int64(orderEntity.ID),
		CustomerID: orderEntity.CustomerID,
		Status:     orderEntity.Status,
		OrderItems: orderItems,
		CreatedAt:  orderEntity.CreatedAt.UnixNano(),
	}, nil
}

// Save converts a domain order into a database entity and persists it.
func (a Adapter) Save(order *domain.Order) error {
	var orderItems []OrderItem
	for _, item := range order.OrderItems {
		orderItems = append(orderItems, OrderItem{
			ProductCode: item.ProductCode,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}

	orderModel := Order{
		CustomerID: order.CustomerID,
		Status:     order.Status,
		OrderItems: orderItems,
	}

	res := a.db.Create(&orderModel)
	if res.Error == nil {
		order.ID = int64(orderModel.ID)
	}

	return res.Error
}
