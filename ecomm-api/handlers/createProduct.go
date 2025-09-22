package handlers

import (
	"net/http"

	"github.com/rafidoth/ecomm/ecomm-api/models"
)

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	// if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
	// 	log.Fatalf("Unable to extract JSON from the request.")
	// }
	err := h.rcvJson(r, &p)
	if err != nil {
		http.Error(w, "error processing request body", http.StatusInternalServerError)
	}

	product, err := h.ecomm_store.CreateProduct(&h.ctx, &p)
	product.Print()

	if err != nil {
		http.Error(w, "error creating product", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusCreated)
	h.sendJson(w, product)
}
