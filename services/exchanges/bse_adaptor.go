package exchanges

import (
	"fmt"
	"math/rand"
	"time"
	"zerodha/models"
)

type BSEAdaptor struct {
	BaseAdaptor
}

func (b *BSEAdaptor) PlaceOrderOnExchange(order *models.Order) (string, error) {
	fmt.Printf("PLaced order %s on BSE Exchange: ", order.OrderID)
	return "bse-exchangeOrderID", nil
}

func (b *BSEAdaptor) Start() {

	go func() {
		fmt.Println(">>> [BSE SIMULATOR] Connecting to NSE stream...")

		time.Sleep(1 * time.Second)
		fmt.Println(">>> [BSE SIMULATOR] Stream Connected.")

		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				executionID := fmt.Sprintf("TXN-%d", rand.Intn(100000))
				orderID := "ORD-123"
				qty := 10
				price := 2550.75

				fmt.Printf("\n[EXCHANGE] Incoming Trade Detected: Order %s, Qty %d\n", orderID, qty)

				if b.BaseAdaptor.Listener != nil {
					b.BaseAdaptor.Listener.OnExecution(executionID, qty, price, orderID)
				}
			}
		}

	}()
}
