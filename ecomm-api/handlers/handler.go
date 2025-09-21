package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/rafidoth/ecomm/ecomm-api/models"
	"github.com/rafidoth/ecomm/ecomm-api/store"
)

type Handler struct {
	ctx         context.Context
	ecomm_store *store.Store
}

func NewHandler(store *store.Store) *Handler {
	return &Handler{
		ecomm_store: store,
		ctx:         context.Background(),
	}
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		log.Fatalf("Unable to extract JSON from the request.")
	}

	p.Print()

	product, err := h.ecomm_store.CreateProduct(&h.ctx, &p)
	product.Print()

	if err != nil {
		http.Error(w, "error creating product", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	qParams := r.URL.Query()
	limit_param := qParams.Get("limit")
	limit, err := strconv.Atoi(limit_param)
	l := int16(limit)
	if err != nil {
		http.Error(w, "Limit should be a valid number", http.StatusBadRequest)
	}

	products, err := h.ecomm_store.ListProducts(&h.ctx, l)
	fmt.Println(products)

	if err != nil {
		http.Error(w, "error fetching product list", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(products)
}
