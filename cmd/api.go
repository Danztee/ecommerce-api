package main

import (
	"log"
	"net/http"
	"time"

	repo "github.com/Danztee/ecommerce-api/internal/adapters/postgresql/sqlc"
	"github.com/Danztee/ecommerce-api/internal/orders"
	"github.com/Danztee/ecommerce-api/internal/products"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func (app *application) mount() http.Handler {

	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID) // important for rate limiting
	r.Use(middleware.RealIP)    // important for rate limiting
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer) // recover from crashes

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good "))
	})

	productService := products.NewService(repo.New(app.db))
	productHandler := products.NewHandler(productService)
	r.Get("/products", productHandler.ListProducts)
	r.Post("/products", productHandler.CreateProduct)
	r.Get("/products/{id}", productHandler.FindProductByID)

	orderService := orders.NewService(repo.New(app.db), *app.db)
	orderHandler := orders.NewHandler(orderService)
	r.Post("/orders", orderHandler.PlaceOrder)
	r.Get("/orders/{id}", orderHandler.FindOrderByID)

	return r

}

func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Printf("starting server on %s", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config Config
	db     *pgx.Conn
}

type Config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
