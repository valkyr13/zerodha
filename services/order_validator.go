package services

import (
	"fmt"
	"zerodha/models"
)

type OrderValidator interface {
	Validate(order *models.Order) error
	// SetNext(v OrderValidator) OrderValidator
}

type orderValidator struct{}

func NewOrderValidator() *orderValidator {
	return &orderValidator{}
}

// func (b *orderValidator) SetNext(v OrderValidator) OrderValidator {
// 	b.next = v
// 	return v
// }

func (b *orderValidator) Validate(o *models.Order) error {
	fmt.Printf("Validation compeleted for order %s ", o.OrderID)
	return nil
}
