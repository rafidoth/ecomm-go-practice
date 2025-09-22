package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rafidoth/ecomm/ecomm-api/models"
)

func (s *Store) ListProducts(ctx *context.Context, limit int16) ([]models.Product, error) {
	var products []models.Product
	err := s.txDB(ctx, func(tx pgx.Tx) error {
		listProducts := `
		select
			id, name, image, category, description, rating, num_reviews,
			price, count_in_stock, created_at, updated_at
		from products
		order by name asc
		limit $1
	`
		rows, err := tx.Query(
			*ctx,
			listProducts,
			limit,
		)

		products, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.Product])
		fmt.Println("test ", products[0].Name)

		if err != nil {
			return err
		}

		return err
	})
	return products, err
}
