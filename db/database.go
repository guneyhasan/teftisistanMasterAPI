package db

import (
	"log"
	"os"
	"teftisistanMasterAPI/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = DB.AutoMigrate(&models.Tenant{})
	if err != nil {
		log.Fatalf("Failed to execute database migrations: %v", err)
	}

	log.Println("Database connection established and migrations run successfully")
}
