package orders

type orderItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

type createOrderItemParams struct {
	CustomerID int64       `json:"customer_id"`
	Items      []orderItem `json:"items"`
}
