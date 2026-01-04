package main

import (
	"fmt"
	"sync"
	"time"
	"zerodha/constants"
	"zerodha/models"
	"zerodha/repository"
	"zerodha/services"
	"zerodha/services/exchanges"
)

func main() {
	fmt.Println("initiated program from main")
	order := models.NewMarketOrder(models.Buy, "GOLD-ETF", "00van-dan000", 100, constants.NSE)
	fmt.Println("order: ", order.Order.Status())

	repo := repository.NewOrderRepository()
	validator := services.NewOrderValidator()
	nse, err := exchanges.NewExchangeAdaptor(constants.NSE)

	if err != nil {
		fmt.Printf("failed to initialse exchange adaptor")
	}

	orderCache := make(map[string]*models.Order)
	sharedMu := &sync.RWMutex{}

	execMgr := services.NewExecutionManager(repo, orderCache, sharedMu)
	orderMgr := services.NewOrderManager(repo, nse, orderCache, validator, sharedMu)

	_, err = orderMgr.PlaceOrder(&order.Order)
	if err != nil {
		fmt.Printf("Order Placement Failed: %v\n", err)
		return
	}

	nse.RegisterListener(execMgr)

	nse.Start()

	fmt.Println("[Main] System live. Waiting for executions (15s)...")

	time.Sleep(15 * time.Second)

	fmt.Println("=== SHUTTING DOWN ===")
}
