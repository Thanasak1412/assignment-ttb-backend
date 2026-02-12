package main

import (
	"log"
	"testing"

	"example.com/assignment-ttb-backend/models"
	"example.com/assignment-ttb-backend/storage"
)

// TestSaveAndRetrieveAssignment tests saving and retrieving assignments
func TestSaveAndRetrieveAssignment(t *testing.T) {
	assignment := models.Assignment{
		ID:    "test-1",
		Title: "Test Assignment",
	}

	err := storage.SaveAssignment(assignment)
	if err != nil {
		t.Fatalf("Failed to save assignment: %v", err)
	}

	retrieved, err := storage.GetAssignment("test-1")
	if err != nil {
		t.Fatalf("Failed to retrieve assignment: %v", err)
	}

	if retrieved.ID != assignment.ID {
		t.Errorf("Expected ID %s, got %s", assignment.ID, retrieved.ID)
	}

	if retrieved.Title != assignment.Title {
		t.Errorf("Expected title %s, got %s", assignment.Title, retrieved.Title)
	}
}

// TestGetAllAssignments tests retrieving all assignments
func TestGetAllAssignments(t *testing.T) {
	all := storage.GetAllAssignments()
	if len(all) == 0 {
		log.Println("No assignments found")
	}
}

// TestDeleteAssignment tests deleting an assignment
func TestDeleteAssignment(t *testing.T) {
	assignment := models.Assignment{
		ID:    "test-2",
		Title: "Delete Test",
	}

	storage.SaveAssignment(assignment)
	
	err := storage.DeleteAssignment("test-2")
	if err != nil {
		t.Fatalf("Failed to delete assignment: %v", err)
	}

	_, err = storage.GetAssignment("test-2")
	if err == nil {
		t.Error("Expected error when retrieving deleted assignment")
	}
}
