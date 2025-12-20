package products

import (
	"log"
	"net/http"

	"github.com/Danztee/ecommerce-api/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// 1. call the service to list the products
	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println("error listing products", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. return json in an http response

	products := struct {
		Products []string `json:"products"`
	}{}

	json.WriteJSON(w, http.StatusOK, products)

}
