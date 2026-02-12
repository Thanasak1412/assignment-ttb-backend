package storage

import (
	"errors"
	"sync"

	"example.com/assignment-ttb-backend/models"
)

// InMemoryStore stores assignments in memory
var (
	assignments map[string]models.Assignment
	mutex       sync.RWMutex
)

func init() {
	assignments = make(map[string]models.Assignment)
}

// GetAllAssignments returns all assignments
func GetAllAssignments() []models.Assignment {
	mutex.RLock()
	defer mutex.RUnlock()

	result := make([]models.Assignment, 0, len(assignments))
	for _, a := range assignments {
		result = append(result, a)
	}
	return result
}

// GetAssignment retrieves a single assignment by ID
func GetAssignment(id string) (models.Assignment, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	a, exists := assignments[id]
	if !exists {
		return models.Assignment{}, errors.New("assignment not found")
	}
	return a, nil
}

// SaveAssignment saves or updates an assignment
func SaveAssignment(a models.Assignment) error {
	mutex.Lock()
	defer mutex.Unlock()

	assignments[a.ID] = a
	return nil
}

// DeleteAssignment deletes an assignment by ID
func DeleteAssignment(id string) error {
	mutex.Lock()
	defer mutex.Unlock()

	if _, exists := assignments[id]; !exists {
		return errors.New("assignment not found")
	}
	delete(assignments, id)
	return nil
}
