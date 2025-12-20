package orders

import (
	"log"
	"net/http"
	"strconv"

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

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var tempOrder createOrderItemParams

	if err := json.ReadJSON(r, &tempOrder); err != nil {
		log.Println("error reading order request", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if err != nil {
		log.Println("error creating product", err)

		if err == ErrProductNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.WriteJSON(w, http.StatusCreated, createdOrder)

}

func (h *handler) FindOrderByID(w http.ResponseWriter, r *http.Request) {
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

	order, err := h.service.FindOrderByID(r.Context(), idInt)
	if err != nil {
		log.Println("error finding order", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.WriteJSON(w, http.StatusOK, order)
}
