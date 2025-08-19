package models

import (
	"time"
)

// Workout represents a workout session
type Workout struct {
	ID          uint       `json:"id" gorm:"primary_key"`
	UserID      uint       `json:"user_id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Date        time.Time  `json:"date"`
	Duration    int        `json:"duration"` // in minutes
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Exercises   []Exercise `json:"exercises" gorm:"foreignkey:WorkoutID"`
}

// Exercise represents an exercise within a workout
type Exercise struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	WorkoutID   uint      `json:"workout_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"` // e.g., "strength", "cardio", "flexibility"
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Sets        []Set     `json:"sets" gorm:"foreignkey:ExerciseID"`
}

// Set represents a set within an exercise
type Set struct {
	ID         uint      `json:"id" gorm:"primary_key"`
	ExerciseID uint      `json:"exercise_id"`
	Reps       int       `json:"reps"`
	Weight     float64   `json:"weight"`   // in kg
	Duration   int       `json:"duration"` // in seconds
	Distance   float64   `json:"distance"` // in meters
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// User represents a user of the application
type User struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	Username  string    `json:"username" gorm:"unique"`
	Email     string    `json:"email" gorm:"unique"`
	Password  string    `json:"-"` // password hash, not exposed in JSON
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Workouts  []Workout `json:"workouts" gorm:"foreignkey:UserID"`
}

// WorkoutRequest represents the request structure for creating/updating workouts
type WorkoutRequest struct {
	Name        string            `json:"name" binding:"required"`
	Description string            `json:"description"`
	Date        time.Time         `json:"date"`
	Duration    int               `json:"duration"`
	Exercises   []ExerciseRequest `json:"exercises"`
}

// ExerciseRequest represents the request structure for creating/updating exercises
type ExerciseRequest struct {
	Name        string       `json:"name" binding:"required"`
	Description string       `json:"description"`
	Category    string       `json:"category"`
	Sets        []SetRequest `json:"sets"`
}

// SetRequest represents the request structure for creating/updating sets
type SetRequest struct {
	Reps     int     `json:"reps"`
	Weight   float64 `json:"weight"`
	Duration int     `json:"duration"`
	Distance float64 `json:"distance"`
	Notes    string  `json:"notes"`
}

// WorkoutResponse represents the response structure for workouts
type WorkoutResponse struct {
	ID          uint               `json:"id"`
	UserID      uint               `json:"user_id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Date        time.Time          `json:"date"`
	Duration    int                `json:"duration"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	Exercises   []ExerciseResponse `json:"exercises"`
}

// ExerciseResponse represents the response structure for exercises
type ExerciseResponse struct {
	ID          uint          `json:"id"`
	WorkoutID   uint          `json:"workout_id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Category    string        `json:"category"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Sets        []SetResponse `json:"sets"`
}

// SetResponse represents the response structure for sets
type SetResponse struct {
	ID         uint      `json:"id"`
	ExerciseID uint      `json:"exercise_id"`
	Reps       int       `json:"reps"`
	Weight     float64   `json:"weight"`
	Duration   int       `json:"duration"`
	Distance   float64   `json:"distance"`
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
