package database

import (
	"gin-example/products"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

// Open connects to SQLite and creates the products table.
func Open(path string) (*gorm.DB, error) {
	// Use the existing SQLite driver, which works without CGO.
	db, err := gorm.Open(sqlite.Dialector{DriverName: "sqlite", DSN: path}, &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	err = db.AutoMigrate(&products.Product{})
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	return db, nil
}
