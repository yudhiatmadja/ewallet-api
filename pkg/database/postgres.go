package database 

import (
	"fmt"
	"log"
	"ewallet-api/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	dsn := "host=localhost user=postgres password=password dbname=ewallet port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database. \n", err)
	}
	fmt.Println("Database connection established.")

	// Auto-migrate the User and Wallet models
	err = db.AutoMigrate(&domain.User{}, &domain.Wallet{})
	if err != nil {
		log.Fatal("Failed to auto-migrate database. \n", err)
	}
	fmt.Println("Database auto-migration completed.")

	return db

}