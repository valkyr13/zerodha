package repository

import (
	"fmt"
	"zerodha/models"
)

type OrderRepository interface {
	Save(order *models.Order) error
	GetOrder(orderID string) (*models.Order, error)
	GetAllOrders(dematID string) ([]models.Order, error)
}

// we can extend this if we need to . for simplification

type orderRepository struct {
	// db instance
}

func NewOrderRepository() *orderRepository {
	return &orderRepository{}
}

func (or *orderRepository) Save(order *models.Order) error {
	fmt.Printf("saved in DB")
	return nil
}

func (or *orderRepository) GetAllOrders(id string) ([]models.Order, error) {
	fmt.Println("[DB] Fetched all orders")
	return make([]models.Order, 0, 10), nil
}

func (or *orderRepository) GetOrder(orderID string) (*models.Order, error) {
	fmt.Println("[DB] Fetched order")
	order := models.Order{OrderID: orderID}
	return &order, nil
}
