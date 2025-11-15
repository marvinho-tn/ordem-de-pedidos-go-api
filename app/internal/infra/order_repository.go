package infra

import (
	"app/internal/domain"
	"database/sql"

	"github.com/google/uuid"
)

type PostgresOrderRepository struct {
	DB *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{DB: db}
}

func (r *PostgresOrderRepository) Add(order *domain.Order) error {
	if order.ID == "" {
		order.ID = uuid.New().String()
	}

	query := `INSERT INTO orders (id, user_id, total, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.DB.Exec(query, order.ID, order.UserID, order.TotalAmount, order.CreatedAt)
	return err
}
