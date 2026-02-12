package storage

import (
	"time"

	"example.com/assignment-ttb-backend/models"
)

// SeedData populates the storage with example assignments
func SeedData() {
	now := time.Now()

	exampleAssignments := []models.Assignment{
		{
			ID:          "assign-001",
			Title:       "Complete Math Assignment",
			Description: "Solve problems 1-50 from chapter 5 on quadratic equations",
			Status:      "pending",
			DueDate:     now.AddDate(0, 0, 7),
			CreatedAt:   now.AddDate(0, 0, -2),
			UpdatedAt:   now.AddDate(0, 0, -2),
		},
		{
			ID:          "assign-002",
			Title:       "Write Essay on Climate Change",
			Description: "Write a 2000-word essay discussing the impacts of climate change and mitigation strategies",
			Status:      "in-progress",
			DueDate:     now.AddDate(0, 0, 5),
			CreatedAt:   now.AddDate(0, 0, -5),
			UpdatedAt:   now,
		},
		{
			ID:          "assign-003",
			Title:       "Physics Lab Report",
			Description: "Document and analyze results from the pendulum motion experiment",
			Status:      "completed",
			DueDate:     now.AddDate(0, 0, -1),
			CreatedAt:   now.AddDate(0, 0, -10),
			UpdatedAt:   now.AddDate(0, 0, -1),
		},
		{
			ID:          "assign-004",
			Title:       "Create Presentation on World History",
			Description: "Prepare a 15-minute presentation on the French Revolution with 20+ slides",
			Status:      "pending",
			DueDate:     now.AddDate(0, 0, 14),
			CreatedAt:   now.AddDate(0, 0, -1),
			UpdatedAt:   now.AddDate(0, 0, -1),
		},
		{
			ID:          "assign-005",
			Title:       "Programming Project",
			Description: "Build a Todo application in Go with REST API endpoints and unit tests",
			Status:      "in-progress",
			DueDate:     now.AddDate(0, 0, 10),
			CreatedAt:   now.AddDate(0, 0, -7),
			UpdatedAt:   now.AddDate(0, 0, -1),
		},
		{
			ID:          "assign-006",
			Title:       "Biology Field Study",
			Description: "Document local wildlife and plant species in the nature reserve",
			Status:      "pending",
			DueDate:     now.AddDate(0, 0, 21),
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "assign-007",
			Title:       "Read and Summarize Book",
			Description: "Read 'The Great Gatsby' and write a 500-word summary with analysis",
			Status:      "completed",
			DueDate:     now.AddDate(0, 0, -3),
			CreatedAt:   now.AddDate(0, 0, -14),
			UpdatedAt:   now.AddDate(0, 0, -3),
		},
		{
			ID:          "assign-008",
			Title:       "Chemistry Lab Safety Training",
			Description: "Complete online safety training and submit certification",
			Status:      "in-progress",
			DueDate:     now.AddDate(0, 0, 3),
			CreatedAt:   now.AddDate(0, 0, -4),
			UpdatedAt:   now.AddDate(0, 0, -1),
		},
	}

	mutex.Lock()
	defer mutex.Unlock()

	for _, assignment := range exampleAssignments {
		assignments[assignment.ID] = assignment
	}
}
