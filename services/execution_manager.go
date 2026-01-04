package services

import (
	"fmt"
	"sync"
	"zerodha/models"
	"zerodha/repository"
)

type executionManager struct {
	orderRepo repository.OrderRepository
	mu        *sync.RWMutex
	orders    map[string]*models.Order
}

func NewExecutionManager(oRepo repository.OrderRepository, orders map[string]*models.Order, sharedMu *sync.RWMutex) *executionManager {
	return &executionManager{
		orderRepo: oRepo,
		orders:    orders,
		mu:        sharedMu,
	}
}

func (em *executionManager) OnExecution(executionID string, qty int, price float64, orderID string) error {
	em.mu.RLock()
	order, exists := em.orders[orderID]
	em.mu.RUnlock()

	if !exists {
		return fmt.Errorf("order %s not found in active cache", orderID)
	}

	err := order.UpdateFilledQty(qty)
	if err != nil {
		return fmt.Errorf("failed to update demain state: %w", err)
	}

	err = em.orderRepo.Save(order)
	if err != nil {
		fmt.Printf("CRITICAL: Persistence failed for order %s\n", orderID)
	}

	status := order.Status()
	if status == models.Filled || status == models.Cancelled || status == models.Rejected {
		em.mu.Lock()
		delete(em.orders, orderID)
		em.mu.Unlock()
	}

	return nil
}
