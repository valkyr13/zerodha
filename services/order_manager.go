package services

import (
	"fmt"
	"sync"
	"zerodha/models"
	"zerodha/repository"
	"zerodha/services/exchanges"
)

type OrderManager interface {
	CancelOrder(orderID string) error
	PlaceOrder(order *models.Order) (string, error)
}

type orderManager struct {
	orderRepo       repository.OrderRepository
	exchangeAdaptor exchanges.ExchangeAdaptor
	orders          map[string]*models.Order
	orderValidator  OrderValidator
	mu              *sync.RWMutex
}

func NewOrderManager(oRepo repository.OrderRepository, exAdaptor exchanges.ExchangeAdaptor, oCache map[string]*models.Order, oValidator OrderValidator, sharedMu *sync.RWMutex) *orderManager {
	return &orderManager{
		orderRepo:       oRepo,
		exchangeAdaptor: exAdaptor,
		orders:          oCache,
		orderValidator:  oValidator,
		mu:              sharedMu,
	}
}

func (om *orderManager) PlaceOrder(order *models.Order) (orderExchangeID string, err error) {
	err = om.orderValidator.Validate(order)

	if err != nil {
		fmt.Printf("Order validation failed for order %s.", order.OrderID)
		return "", err
	}

	orderExchangeID, err = om.exchangeAdaptor.PlaceOrderOnExchange(order)

	if err != nil {
		fmt.Printf("Order placement failed for order %s.", order.OrderID)
		return "", err
	}

	order.ExchangeOrderID = orderExchangeID

	om.mu.Lock()
	om.orders[order.OrderID] = order
	om.mu.Unlock()

	err = om.orderRepo.Save(order)
	if err != nil {
		return "", err
	}
	return orderExchangeID, nil

}

func (om *orderManager) CancelOrder(orderID string) (err error) {
	om.mu.RLock()
	order := om.orders[orderID]
	om.mu.RUnlock()

	if order == nil {
		order, err = om.orderRepo.GetOrder(orderID)
	}

	if order != nil && err == nil {
		err = order.CancelOrder()
	}

	return err
}
