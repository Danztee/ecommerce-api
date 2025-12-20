package products

import (
	"log"
	"net/http"
	"strconv"

	repo "github.com/Danztee/ecommerce-api/internal/adapters/postgresql/sqlc"
	"github.com/Danztee/ecommerce-api/internal/json"
	"github.com/go-chi/chi/v5"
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
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println("error listing products", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusOK, products)

}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product repo.Product
	if err := json.ReadJSON(r, &product); err != nil {
		log.Println("error reading product", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, err := h.service.CreateProduct(r.Context(), product)
	if err != nil {
		log.Println("error creating product", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusOK, product)
}

func (h *handler) FindProductByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		log.Println("error: id parameter is missing")
		http.Error(w, "id parameter is required", http.StatusBadRequest)
		return
	}

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		log.Println("error parsing id", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, err := h.service.FindProductByID(r.Context(), idInt)
	if err != nil {
		log.Println("error finding product", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusOK, product)
}
