package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Prakharpandey007/go-bookstore/pkg/config"
	"github.com/Prakharpandey007/go-bookstore/pkg/models"
	"github.com/Prakharpandey007/go-bookstore/pkg/routes"
)

func main() {
	// ✅ Connect DB here
	config.Connect()
	db := config.GetDB()

	// ✅ Run migrations
	db.AutoMigrate(&models.Book{})
	models.SetDB(db)

	// Start server
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)
	log.Fatal(http.ListenAndServe(":9010", r))
}
