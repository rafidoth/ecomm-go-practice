package handlers

import (
	"fmt"
	"net/http"
	"strconv"
)

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	limit_param := h.getQueryParam(r, "limit")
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

	w.WriteHeader(http.StatusCreated)
	h.sendJson(w, products)
}
