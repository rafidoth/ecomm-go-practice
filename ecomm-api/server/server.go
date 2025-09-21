package server

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rafidoth/ecomm/ecomm-api/models"
)

type ProductHandlers interface {
	ListProducts(w http.ResponseWriter, r *http.Request)
	CreateProduct(w http.ResponseWriter, r *http.Request)
}

type ProductStore interface {
	CreateProduct(ctx *context.Context, p *models.Product) (*models.Product, error)
	ListProducts(ctx *context.Context, limit int16) ([]models.Product, error)
}

type ProductServer struct {
	router   *chi.Mux
	store    ProductStore
	handlers ProductHandlers
}

func NewProductServer(st ProductStore, h ProductHandlers) *ProductServer {
	return &ProductServer{
		router:   chi.NewRouter(),
		store:    st,
		handlers: h,
	}
}

func (ps *ProductServer) RegisterRoutes() {
	ps.router.Route("/products", func(r chi.Router) {
		r.Post("/", ps.handlers.CreateProduct)
		r.Get("/", ps.handlers.ListProducts)
	})
}

func (ps *ProductServer) Start(addr string) {
	if addr == "" {
		addr = "8888"
	}
	fmt.Printf("Product Server is starting at %v \n", addr)
	err := http.ListenAndServe(":"+addr, ps.router)
	if err != nil {
		log.Fatal("ListenAndServe error: ", err)
	}

}
