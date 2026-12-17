package database

import (
	"gin-example/products"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Open connects to PostgreSQL and creates the products table.
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	err = db.AutoMigrate(&products.Product{})
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	return db, nil
}
