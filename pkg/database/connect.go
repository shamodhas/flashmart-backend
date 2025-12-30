package database

import (
	"fmt"
	"log"
	"os"

	"github.com/shamodhas/flashmart-pro/internal/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Database Connection Failed: ", err)
	}

	// Auto-Migrate Tables
	err = db.AutoMigrate(&domain.User{}, &domain.Product{})
	if err != nil {
		log.Fatal("❌ Migration Failed: ", err)
	}

	log.Println("✅ Database Connected & Migrated")
	return db
}