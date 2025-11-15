package domain

type OrderRepository interface {
	Add(order *Order) error
}
