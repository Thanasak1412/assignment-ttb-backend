package main

import (
	"encoding/json"
	"log"
	"net/http"

	"example.com/assignment-ttb-backend/handlers"
	"example.com/assignment-ttb-backend/storage"
	"github.com/gorilla/mux"
)

func main() {
	// Seed example data
	storage.SeedData()

	router := mux.NewRouter()

	// Assignment endpoints
	router.HandleFunc("/api/v1/assignments", handlers.GetAssignments).Methods("GET")
	router.HandleFunc("/api/v1/assignments", handlers.CreateAssignment).Methods("POST")
	router.HandleFunc("/api/v1/assignments/{id}", handlers.GetAssignment).Methods("GET")
	router.HandleFunc("/api/v1/assignments/{id}", handlers.UpdateAssignment).Methods("PUT")
	router.HandleFunc("/api/v1/assignments/{id}", handlers.DeleteAssignment).Methods("DELETE")

	// Health check endpoint
	router.HandleFunc("/health", healthCheck).Methods("GET")

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
