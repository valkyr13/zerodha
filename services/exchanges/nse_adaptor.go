package exchanges

import (
	"fmt"
	"math/rand"
	"time"
	"zerodha/models"
)

type NSEAdaptor struct {
	BaseAdaptor
}

func (n *NSEAdaptor) PlaceOrderOnExchange(order *models.Order) (string, error) {
	fmt.Printf("PLaced order %s on NSE Exchange: ", order.OrderID)
	return "nse-exchangeOrderID", nil
}

func (n *NSEAdaptor) Start() {
	go func() {
		fmt.Println(">>> [NSE SIMULATOR] Connecting to NSE stream...")

		time.Sleep(1 * time.Second)
		fmt.Println(">>> [NSE SIMULATOR] Stream Connected.")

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

				if n.BaseAdaptor.Listener != nil {
					fmt.Println(n.BaseAdaptor.Listener.OnExecution(executionID, qty, price, orderID))
				}
			}
		}
	}()
}
