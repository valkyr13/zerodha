package models

import (
	"fmt"
	"sync"
	"zerodha/constants"
)

type OrderStatus int

const (
	Created OrderStatus = iota
	Open
	PartiallyFilled
	Filled
	Cancelled
	Rejected
)

func (s OrderStatus) String() string {
	labels := [...]string{"CREATED", "OPEN", "PARTIALLY_FULFILLED", "FILLED", "CANCELLED", "REJECTED"}

	if int(s) < 0 || int(s) >= len(labels) {
		return "UNKNOWN"
	}

	return labels[s]
}

var validTransitons = map[OrderStatus][]OrderStatus{
	Created:         {Open, Rejected},
	Open:            {PartiallyFilled, Filled, Cancelled, Rejected},
	PartiallyFilled: {Filled, Cancelled},
}

type OrderType string

const (
	Buy  = "BUY"
	Sell = "SELL"
)

type Order struct {
	OrderID         string
	DematID         string
	InstrumentID    string
	OrderType       OrderType
	orderStatus     OrderStatus
	Exchange        constants.Exchange
	Quantity        int
	filledQty       int
	ExchangeOrderID string
	mu              sync.Mutex
}

type LimitOrder struct {
	Order      Order
	limitPrice float64
}

type MarketOrder struct {
	Order Order
}

func NewOrder(ot OrderType, instrumentID, dematID string, qty int, exchange constants.Exchange) *Order {
	return &Order{
		OrderID:      "ORD-123",
		DematID:      dematID,
		InstrumentID: instrumentID,
		OrderType:    ot,
		Quantity:     qty,
	}
}

func NewLimitOrder(ot OrderType, instrumentID, dematID string, qty int, exchange constants.Exchange, limitPrice float64) *LimitOrder {
	return &LimitOrder{
		Order:      *NewOrder(ot, instrumentID, dematID, qty, exchange),
		limitPrice: limitPrice,
	}
}

func NewMarketOrder(ot OrderType, instrumentID, dematID string, qty int, exchange constants.Exchange) *MarketOrder {
	return &MarketOrder{
		Order: *NewOrder(ot, instrumentID, dematID, qty, exchange),
	}
}

func (o *Order) UpdateStatus(oStatus OrderStatus) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	transitions, exists := validTransitons[o.orderStatus]

	if !exists {
		return fmt.Errorf("invalid transition for order %s: cannot transition from %s to %s", o.OrderID, o.orderStatus, oStatus)
	}

	for _, transition := range transitions {
		if transition == oStatus {
			o.orderStatus = oStatus
			return nil
		}
	}

	return fmt.Errorf("invalid transition for order %s: cannot transition from %s to %s", o.OrderID, o.orderStatus, oStatus)
}

func (o *Order) CancelOrder() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.orderStatus == Rejected || o.orderStatus == Filled {
		return fmt.Errorf("invalid transition for order %s: cannot transition from %s to %s", o.OrderID, o.orderStatus, Cancelled.String())
	}

	o.orderStatus = Cancelled
	return nil
}

func (o *Order) UpdateFilledQty(qty int) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if (o.filledQty + qty) > o.Quantity {
		return fmt.Errorf("overfill detected for order %s: total would exceed quantity", o.OrderID)
	}

	o.filledQty += qty

	if o.filledQty == o.Quantity {
		o.orderStatus = Filled
	} else {
		o.orderStatus = PartiallyFilled
	}

	return nil
}

// Status returns the current order status (Thread-safe)
func (o *Order) Status() OrderStatus {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.orderStatus
}

// FilledQty returns the current filled quantity (Thread-safe)
func (o *Order) FilledQty() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.filledQty
}

/*

"The internal sync.Mutex ensures that state transitions are atomic. Even if a user clicks cancel exactly when a trade occurs, the lock forces these events into a sequence. Once the first event completes, the second event's validation logic (the 'Rule Book') will catch the conflict and prevent an illegal state change, ensuring our local data stays in sync with the financial reality."


*/
