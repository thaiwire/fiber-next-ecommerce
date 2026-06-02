package db

import (
	"fmt"
	"log"

	"next-commerce/config"
	"next-commerce/internal/core/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect เชื่อมต่อกับฐานข้อมูล PostgreSQL และทำ AutoMigrate
func Connect(config *config.Config) *gorm.DB {
	// สร้าง connection string สำหรับเชื่อมต่อกับ PostgreSQL
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName,
	)

	// เชื่อมต่อกับฐานข้อมูล PostgreSQL โดยใช้ GORM
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// สร้างตารางในฐานข้อมูลตามโมเดลที่กำหนด
	MigrateDatabase(db)

	log.Println("Successfully connected to database")
	return db
}

// MigrateDatabase ทำการ migrate โครงสร้างฐานข้อมูลตามโมเดลที่กำหนด
func MigrateDatabase(db *gorm.DB) {
	err := db.AutoMigrate(
		&domain.Role{},
		&domain.Permission{},
		&domain.User{},
		&domain.Category{},
		&domain.Product{},
		&domain.Order{},
		&domain.OrderItem{},
		&domain.Cart{},
		&domain.CartItem{},
		&domain.Transaction{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Successfully migrated database")
}
