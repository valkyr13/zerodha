package exchanges

import (
	"fmt"
	"zerodha/constants"
	"zerodha/models"
)

type ExchangeAdaptor interface {
	PlaceOrderOnExchange(order *models.Order) (string, error)
	RegisterListener(l ExecutionListener) error
	Start()
}

type BaseAdaptor struct {
	Listener ExecutionListener
}

func NewExchangeAdaptor(exType constants.Exchange) (ExchangeAdaptor, error) {
	switch exType {
	case constants.NSE:
		return &NSEAdaptor{}, nil
	case constants.BSE:
		return &BSEAdaptor{}, nil
	default:
		return nil, fmt.Errorf("Failed to initilise adaptor")
	}
}

func (e *BaseAdaptor) RegisterListener(el ExecutionListener) error {
	e.Listener = el
	return nil
}
