package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafidoth/ecomm/ecomm-api/models"
)




type Store struct{
	db *pgxpool.Pool	
}



func NewStore(conn *pgxpool.Pool) *Store{
	return &Store{
		db : conn,
	}
}



func (s *Store) CreateProduct(ctx *context.Context, p *models.Product)(error){
	createProduct:= `
		INSERT INTO products (
			name, image, category, description, rating, num_reviews,
			price, count_in_stock, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		) RETURNING id
	`

	tx, err := s.db.Begin(context.Background())
	if err != nil {
	    return err
	}

	defer tx.Rollback(context.Background())

	var lastInsertID int64
	err = tx.QueryRow(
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
		p.CreatedAt,
		p.UpdatedAt,
	).Scan(&lastInsertID)	

	if err != nil {
	    return err
	}

	err = tx.Commit(context.Background())
	if err != nil {
	    return err
	}

	return nil
}

func (s *Store) ListProducts(ctx *context.Context, limit int) ([]*models.Product, error) {
	listProducts := `
		SELECT
			id, name, image, category, description, rating, num_reviews,
			price, count_in_stock, created_at, updated_at
		FROM products
		ORDER BY name ASC
		LIMIT $1
	`

	rows, err := s.db.Query(*ctx, listProducts, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*models.Product

	for rows.Next() {
		var p models.Product
		err := rows.Scan(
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
		if err != nil {
			return nil, err
		}
		products = append(products, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (s *Store) UpdateProduct(ctx *context.Context, p *models.Product) error {
	updateProduct := `
		UPDATE products
		SET
			name = $1,
			image = $2,
			category = $3,
			description = $4,
			rating = $5,
			num_reviews = $6,
			price = $7,
			count_in_stock = $8,
			updated_at = $9
		WHERE id = $10
	`

	tx, err := s.db.Begin(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(
		*ctx,
		updateProduct,
		p.Name,
		p.Image,
		p.Category,
		p.Description,
		p.Rating,
		p.NumReviews,
		p.Price,
		p.CountInStock,
		p.UpdatedAt,
		p.ID,
	)

	if err != nil {
		return err
	}

	return tx.Commit(context.Background())
}

func (s *Store) DeleteProduct(ctx *context.Context, id int64) error {
	deleteProduct := `
		DELETE FROM products
		WHERE id = $1
	`

	tx, err := s.db.Begin(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(*ctx, deleteProduct, id)
	if err != nil {
		return err
	}

	return tx.Commit(context.Background())
}