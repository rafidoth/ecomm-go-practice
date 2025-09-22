package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/rafidoth/ecomm/ecomm-api/models"
)

func (s *Store) CreateProduct(ctx *context.Context, p *models.Product) (*models.Product, error) {
	err := s.txDB(ctx, func(tx pgx.Tx) error {
		createProduct := `
			INSERT INTO products (
				name, image, category, description, rating, num_reviews,
				price, count_in_stock 
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8
			) RETURNING id, name, image, category, description, rating, num_reviews, 
						price, count_in_stock, created_at, updated_at 
		`
		err := tx.QueryRow(
			*ctx,
			createProduct,
			p.Name,
			p.Image,
			p.Category,
			p.Description,
			p.Rating,
			p.NumReviews,
			p.Price,
			p.CountInStock,
		).Scan(
			&p.ID,
			&p.Name,
			&p.Image,
			&p.Category,
			&p.Description,
			&p.Rating,
			&p.NumReviews,
			&p.Price,
			&p.CountInStock,
			&p.CreatedAt,
			&p.UpdatedAt,
		)

		return err
	})
	if err != nil {
		return nil, err
	}

	return p, err
}
