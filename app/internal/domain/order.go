package domain

import "time"

type Order struct {
	ID          string
	UserID      string
	TotalAmount float64
	CreatedAt   time.Time
}
