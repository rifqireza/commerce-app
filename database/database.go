package database

import (
	"commerce/config"
	"commerce/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var (
		host     = config.GetEnv("DB_HOST", "localhost")
		port     = config.GetEnv("DB_PORT", "5432")
		user     = config.GetEnv("DB_USER", "root")
		password = config.GetEnv("DB_PASSWORD", "password")
		dbname   = config.GetEnv("DB_NAME", "commerce_db")
	)

	var err error
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	DB, err = gorm.Open(postgres.Open(psqlInfo), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	fmt.Println("Database connected successfully!")

	err = DB.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.Category{},
		&models.Slider{},
		&models.Product{},
		&models.ProductImage{},
		&models.Review{},
		&models.Address{},
		&models.Order{},
		&models.OrderItem{},
		&models.Cart{},
		&models.Payment{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database", err)
	}

	fmt.Println("Database migrated successfully!")
}
