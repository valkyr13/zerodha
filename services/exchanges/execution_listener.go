package exchanges

type ExecutionListener interface {
	OnExecution(executionID string, qty int, price float64, orderID string) error
}
