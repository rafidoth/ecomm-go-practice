package main

import (
	"log"

	"github.com/rafidoth/ecomm/cmd/config"
	"github.com/rafidoth/ecomm/db"
	"github.com/rafidoth/ecomm/ecomm-api/handlers"
	"github.com/rafidoth/ecomm/ecomm-api/server"
	"github.com/rafidoth/ecomm/ecomm-api/store"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("error loading env : %v \n", err)
	}

	database, err := db.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("error opening db : %v \n", err)
	}

	// product service
	productStore := store.NewProductStore(database.GetDB())
	productHandlers := handlers.NewHandler(productStore)
	srv := server.NewProductServer(productStore, productHandlers)
	srv.RegisterRoutes()
	port := cfg.Port
	srv.Start(port)

}
