package handlers

import (
	"context"
	"encoding/json"
	"net/http"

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

func (h *Handler) getQueryParam(r *http.Request, want string) string {
	qP := r.URL.Query()
	p := qP.Get(want)
	return p
}

func (h *Handler) rcvJson(r *http.Request, container interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(container); err != nil {
		return err
	}
	defer r.Body.Close()
	return nil
}

func (h *Handler) sendJson(rs http.ResponseWriter, obj interface{}) {
	rs.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rs).Encode(obj)
}
