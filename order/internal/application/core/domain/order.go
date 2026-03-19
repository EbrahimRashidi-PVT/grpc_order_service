package domain

import "time"

// OrderItem represents a single product entry within an order.
type OrderItem struct {
	ProductCode string  `json:"product_code"` // Unique code of the product
	UnitPrice   float32 `json:"unit_price"`   // Price of a single product
	Quantity    int32   `json:"quantity"`     // Count of the product
}

// Order represents an aggregate of items purchased by a customer.
type Order struct {
	ID         int64       `json:"id"`          // Unique identifier of the order
	CustomerID int64       `json:"customer_id"` // Owner of the order
	Status     string      `json:"status"`      // Status of the order
	OrderItems []OrderItem `json:"order_items"` // List of items purchased
	CreatedAt  int64       `json:"created_at"`  // Order creation time
}

// NewOrder creates a default order initialized with "Pending" status.
func NewOrder(customerID int64, orderItems []OrderItem) Order {
	return Order{
		CreatedAt:  time.Now().Unix(),
		Status:     "Pending",
		CustomerID: customerID,
		OrderItems: orderItems,
	}
}
