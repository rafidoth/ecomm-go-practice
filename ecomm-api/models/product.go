package models

import (
	"fmt"
	"time"
)

type Product struct {
	ID           int64      `json:"id" db:"id"`
	Name         string     `json:"name" db:"name"`
	Image        string     `json:"image" db:"image"`
	Category     string     `json:"category" db:"category"`
	Description  string     `json:"description" db:"description"`
	Rating       int64      `json:"rating" db:"rating"`
	NumReviews   int64      `json:"num_reviews" db:"num_reviews"`
	Price        float32    `json:"price" db:"price"`
	CountInStock int64      `json:"count_in_stock" db:"count_in_stock"`
	CreatedAt    *time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at" db:"updated_at"`
}

func (p *Product) Print() {
	fmt.Printf("ID: %d\n", p.ID)
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Image: %s\n", p.Image)
	fmt.Printf("Category: %s\n", p.Category)
	fmt.Printf("Description: %s\n", p.Description)
	fmt.Printf("Rating: %d\n", p.Rating)
	fmt.Printf("NumReviews: %d\n", p.NumReviews)
	fmt.Printf("Price: %f\n", p.Price)
	fmt.Printf("CountInStock: %d\n", p.CountInStock)
	if p.CreatedAt != nil {
		fmt.Printf("CreatedAt: %s\n", p.CreatedAt.String())
	}
	if p.UpdatedAt != nil {
		fmt.Printf(" UpdatedAt: %s\n", p.UpdatedAt.String())
	}
}
