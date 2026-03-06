package db

import (
	"customer-service/models"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresDB struct {
	DB *gorm.DB
}

func GetDB() *PostgresDB {
	dsn := "host=localhost user=postgres password=1 dbname=postgres port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// Schema oluştur
	db.Exec("CREATE SCHEMA IF NOT EXISTS gocustomer")

	// schema sec
	db.Exec("SET search_path TO gocustomer")

	migrate(db)

	fmt.Println("Schema ve tablo hazır: customergo ve customers")

	return &PostgresDB{
		DB: db,
	}
}

func migrate(db *gorm.DB) {

	err := db.AutoMigrate(

		&models.Customer{}, // başka modelleri buraya eklersen otomatik oluşur
	)
	if err != nil {
		panic(err)
	}
}
