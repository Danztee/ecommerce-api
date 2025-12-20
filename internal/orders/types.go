package orders

import repo "github.com/Danztee/ecommerce-api/internal/adapters/postgresql/sqlc"

type orderItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
}

type createOrderItemParams struct {
	CustomerID int64       `json:"customer_id"`
	Items      []orderItem `json:"items"`
}

type OrderResponse struct {
	Order repo.Order       `json:"order"`
	Items []repo.OrderItem `json:"items"`
}
