package database

import (
	"fmt"
	"kaizen/config"
	"kaizen/models"
	"log"

	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

var DB *gorm.DB

// InitDatabase initializes the database connection
func InitDatabase(config *config.Config) error {
	var err error

	// Connect to PostgreSQL
	DB, err = gorm.Open("postgres", config.GetDatabaseURL())
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	// Enable GORM logging
	DB.LogMode(true)

	// Auto migrate the schema
	DB.AutoMigrate(&models.User{}, &models.Workout{}, &models.Exercise{}, &models.Set{})

	log.Println("Database connected and migrated successfully")
	return nil
}

// CloseDatabase closes the database connection
func CloseDatabase() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}
