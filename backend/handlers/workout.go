package handlers

import (
	"kaizen/database"
	"kaizen/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateWorkout creates a new workout
func CreateWorkout(c *gin.Context) {
	var request models.WorkoutRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// For now, we'll use a default user ID (1)
	// In a real application, this would come from authentication
	userID := uint(1)

	// Create the workout
	workout := models.Workout{
		UserID:      userID,
		Name:        request.Name,
		Description: request.Description,
		Date:        request.Date,
		Duration:    request.Duration,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := database.GetDB().Create(&workout).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workout"})
		return
	}

	// Create exercises and sets
	for _, exerciseReq := range request.Exercises {
		exercise := models.Exercise{
			WorkoutID:   workout.ID,
			Name:        exerciseReq.Name,
			Description: exerciseReq.Description,
			Category:    exerciseReq.Category,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := database.GetDB().Create(&exercise).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create exercise"})
			return
		}

		// Create sets for this exercise
		for _, setReq := range exerciseReq.Sets {
			set := models.Set{
				ExerciseID: exercise.ID,
				Reps:       setReq.Reps,
				Weight:     setReq.Weight,
				Duration:   setReq.Duration,
				Distance:   setReq.Distance,
				Notes:      setReq.Notes,
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			}

			if err := database.GetDB().Create(&set).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create set"})
				return
			}
		}
	}

	c.JSON(http.StatusCreated, workout)
}

// GetWorkouts retrieves all workouts for a user
func GetWorkouts(c *gin.Context) {
	// For now, we'll use a default user ID (1)
	userID := uint(1)

	var workouts []models.Workout
	if err := database.GetDB().Where("user_id = ?", userID).
		Preload("Exercises.Sets").
		Order("date DESC").
		Find(&workouts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve workouts"})
		return
	}

	c.JSON(http.StatusOK, workouts)
}

// GetWorkout retrieves a specific workout by ID
func GetWorkout(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workout ID"})
		return
	}

	userID := uint(1) // Default user ID

	var workout models.Workout
	if err := database.GetDB().Where("id = ? AND user_id = ?", id, userID).
		Preload("Exercises.Sets").
		First(&workout).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workout not found"})
		return
	}

	c.JSON(http.StatusOK, workout)
}

// UpdateWorkout updates an existing workout
func UpdateWorkout(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workout ID"})
		return
	}

	var request models.WorkoutRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := uint(1) // Default user ID

	// Check if workout exists and belongs to user
	var existingWorkout models.Workout
	if err := database.GetDB().Where("id = ? AND user_id = ?", id, userID).First(&existingWorkout).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workout not found"})
		return
	}

	// Update workout
	updates := map[string]interface{}{
		"name":        request.Name,
		"description": request.Description,
		"date":        request.Date,
		"duration":    request.Duration,
		"updated_at":  time.Now(),
	}

	if err := database.GetDB().Model(&existingWorkout).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update workout"})
		return
	}

	// Delete existing exercises and sets
	database.GetDB().Where("workout_id = ?", id).Delete(&models.Set{})
	database.GetDB().Where("workout_id = ?", id).Delete(&models.Exercise{})

	// Create new exercises and sets
	for _, exerciseReq := range request.Exercises {
		exercise := models.Exercise{
			WorkoutID:   existingWorkout.ID,
			Name:        exerciseReq.Name,
			Description: exerciseReq.Description,
			Category:    exerciseReq.Category,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := database.GetDB().Create(&exercise).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create exercise"})
			return
		}

		for _, setReq := range exerciseReq.Sets {
			set := models.Set{
				ExerciseID: exercise.ID,
				Reps:       setReq.Reps,
				Weight:     setReq.Weight,
				Duration:   setReq.Duration,
				Distance:   setReq.Distance,
				Notes:      setReq.Notes,
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			}

			if err := database.GetDB().Create(&set).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create set"})
				return
			}
		}
	}

	c.JSON(http.StatusOK, existingWorkout)
}

// DeleteWorkout deletes a workout
func DeleteWorkout(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workout ID"})
		return
	}

	userID := uint(1) // Default user ID

	// Check if workout exists and belongs to user
	var workout models.Workout
	if err := database.GetDB().Where("id = ? AND user_id = ?", id, userID).First(&workout).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workout not found"})
		return
	}

	// Delete sets first (due to foreign key constraints)
	database.GetDB().Where("exercise_id IN (SELECT id FROM exercises WHERE workout_id = ?)", id).Delete(&models.Set{})

	// Delete exercises
	database.GetDB().Where("workout_id = ?", id).Delete(&models.Exercise{})

	// Delete workout
	if err := database.GetDB().Delete(&workout).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workout deleted successfully"})
}
