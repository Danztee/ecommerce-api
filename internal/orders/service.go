package orders

import (
	"context"
	"errors"
	"fmt"

	repo "github.com/Danztee/ecommerce-api/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNoStock  = errors.New("product has no enough stock")
)

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder createOrderItemParams) (OrderResponse, error)
	FindOrderByID(ctx context.Context, id int64) (OrderResponse, error)
}

type svc struct {
	repo *repo.Queries
	db   pgx.Conn
}

func NewService(repo *repo.Queries, db pgx.Conn) Service {
	return &svc{
		repo: repo,
		db:   db,
	}
}

func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderItemParams) (OrderResponse, error) {

	if tempOrder.CustomerID == 0 {
		return OrderResponse{}, fmt.Errorf("customer id is required")
	}

	if len(tempOrder.Items) == 0 {
		return OrderResponse{}, fmt.Errorf("at least one items is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return OrderResponse{}, err
	}

	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return OrderResponse{}, err
	}

	for _, item := range tempOrder.Items {
		if item.Quantity <= 0 {
			return OrderResponse{}, fmt.Errorf("quantity must be greater than 0")
		}

		product, err := qtx.FindProductByID(ctx, item.ProductID)
		if err != nil {
			return OrderResponse{}, ErrProductNotFound
		}

		if product.Quantity < item.Quantity {
			return OrderResponse{}, ErrProductNoStock
		}

		_, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
			OrderID:      order.ID,
			ProductID:    item.ProductID,
			Quantity:     item.Quantity,
			PriceInCents: product.PriceInCents,
		})

		if err != nil {
			return OrderResponse{}, err
		}

		newQuantity := product.Quantity - item.Quantity
		_, err = qtx.UpdateProduct(ctx, repo.UpdateProductParams{
			ID:           product.ID,
			Name:         product.Name,
			PriceInCents: product.PriceInCents,
			Quantity:     newQuantity,
		})
		if err != nil {
			return OrderResponse{}, err
		}
	}

	orderItems, err := qtx.FindOrderItemsByOrderID(ctx, order.ID)
	if err != nil {
		return OrderResponse{}, err
	}

	tx.Commit(ctx)

	return OrderResponse{
		Order: order,
		Items: orderItems,
	}, nil

}

func (s *svc) FindOrderByID(ctx context.Context, id int64) (OrderResponse, error) {

	order, err := s.repo.FindOrderByID(ctx, id)
	if err != nil {
		return OrderResponse{}, err
	}

	orderItems, err := s.repo.FindOrderItemsByOrderID(ctx, id)
	if err != nil {
		return OrderResponse{}, err
	}

	return OrderResponse{
		Order: order,
		Items: orderItems,
	}, nil

}
