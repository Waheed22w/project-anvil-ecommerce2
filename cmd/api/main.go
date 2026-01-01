package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Waheed22w/project-anvil-ecommerce/internal/handler"
	"github.com/Waheed22w/project-anvil-ecommerce/pkg/db"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load env vars
	godotenv.Load()

	// Initialize database
	dbConn, err := db.Connect()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer dbConn.Close()

	// Initialize router
	router := mux.NewRouter()

	// Initialize handlers
	productHandler := handler.NewProductHandler(dbConn)
	userHandler := handler.NewUserHandler(dbConn)

	// Register routes
	router.HandleFunc("/health", healthCheck).Methods("GET")
	router.HandleFunc("/api/products", productHandler.ListProducts).Methods("GET")
	router.HandleFunc("/api/products/{id}", productHandler.GetProduct).Methods("GET")
	router.HandleFunc("/api/users", userHandler.CreateUser).Methods("POST")
	router.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}
