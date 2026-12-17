package main

import (
	"gin-example/database"
	"gin-example/products"
	"github.com/gin-gonic/gin"
	"log"
	"os"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := database.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	router := gin.Default()
	products.Register(router, db)
	if err := router.Run(":8080"); err != nil {
		log.Print(err)
	}
}
