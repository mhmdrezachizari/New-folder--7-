package main

import (
	"gin-example/database"
	"gin-example/products"
	"github.com/gin-gonic/gin"
	"log"
)

func main() {
	db, err := database.Open("store.db")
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
