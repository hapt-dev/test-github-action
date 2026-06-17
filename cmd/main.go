package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/phamtuanha21092003/golang-to-ser/internal/adapter/repository/postgres"
	"github.com/phamtuanha21092003/golang-to-ser/internal/adapter/rest"
	usecaseorder "github.com/phamtuanha21092003/golang-to-ser/internal/usecase/order"
	"github.com/phamtuanha21092003/golang-to-ser/pkg/config"
	"github.com/phamtuanha21092003/golang-to-ser/platform/database"
)

func main() {
	config.LoadDBCfg()
	cfg := config.DBCfg()

	db, err := database.NewDatabaseConn(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	productRepo := postgres.NewProductRepository(db)
	inventoryRepo := postgres.NewInventoryRepository(db)
	orderRepo := postgres.NewOrderRepository(db)

	orderUC := usecaseorder.New(orderRepo, productRepo, inventoryRepo)
	orderHandler := rest.NewOrderHandler(orderUC)
	app := rest.NewRouter(orderHandler)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: app,
	}

	go func() {
		log.Println("server running on :8080")

		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutdown server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("server stopped")
}
