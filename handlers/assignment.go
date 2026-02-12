package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"example.com/assignment-ttb-backend/models"
	"example.com/assignment-ttb-backend/storage"
	"github.com/gorilla/mux"
)

// GetAssignments retrieves all assignments
func GetAssignments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	assignments := storage.GetAllAssignments()
	json.NewEncoder(w).Encode(assignments)
}

// CreateAssignment creates a new assignment
func CreateAssignment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req models.CreateAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	assignment := models.Assignment{
		ID:          generateID(),
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		DueDate:     req.DueDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := storage.SaveAssignment(assignment); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to create assignment"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(assignment)
}

// GetAssignment retrieves a single assignment by ID
func GetAssignment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	vars := mux.Vars(r)
	id := vars["id"]

	assignment, err := storage.GetAssignment(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Assignment not found"})
		return
	}

	json.NewEncoder(w).Encode(assignment)
}

// UpdateAssignment updates an existing assignment
func UpdateAssignment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	vars := mux.Vars(r)
	id := vars["id"]

	var req models.UpdateAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	assignment, err := storage.GetAssignment(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Assignment not found"})
		return
	}

	assignment.Title = req.Title
	assignment.Description = req.Description
	assignment.Status = req.Status
	assignment.DueDate = req.DueDate
	assignment.UpdatedAt = time.Now()

	if err := storage.SaveAssignment(assignment); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to update assignment"})
		return
	}

	json.NewEncoder(w).Encode(assignment)
}

// DeleteAssignment deletes an assignment
func DeleteAssignment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	vars := mux.Vars(r)
	id := vars["id"]

	if err := storage.DeleteAssignment(id); err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Assignment not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// generateID creates a simple ID (in production, use UUID)
func generateID() string {
	return time.Now().Format("20060102150405")
}
