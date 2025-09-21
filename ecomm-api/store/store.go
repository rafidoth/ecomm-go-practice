package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafidoth/ecomm/ecomm-api/models"
)

type Store struct {
	db *pgxpool.Pool
}

func NewProductStore(pool *pgxpool.Pool) *Store {
	return &Store{
		db: pool,
	}
}

// txDB is used to wrap the db interaction inside transaction with rollback facility.
func (s *Store) txDB(ctx *context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.db.Begin(context.Background())
	if err != nil {
		return err
	}

	defer tx.Rollback(context.Background())

	err = fn(tx)

	if err != nil {
		return err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return err
	}

	return nil

}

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
