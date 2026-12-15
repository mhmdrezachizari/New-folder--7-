package products

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Product struct {
	ID    int64  `json:"id" gorm:"primaryKey"`
	Name  string `json:"name" binding:"required"`
	Price int64  `json:"price" binding:"gte=0"`
	Stock int64  `json:"-" gorm:"column:stock"`
}

func Register(router *gin.Engine, db *gorm.DB) {
	// نمایش همه محصولات
	router.GET("/api/products", func(c *gin.Context) {
		var products []Product

		if err := db.Order("id").Find(&products).Error; err != nil {
			c.JSON(500, gin.H{"error": "Cannot read products"})
			return
		}

		c.JSON(200, products)
	})

	// افزودن محصول
	router.POST("/api/products", func(c *gin.Context) {
		var p Product

		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(400, gin.H{"error": "Enter a name and a non-negative integer price"})
			return
		}

		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" {
			c.JSON(400, gin.H{"error": "errro name "})
			return
		}

		p.Stock = 10

		if err := db.Create(&p).Error; err != nil {
			c.JSON(500, gin.H{"error": "Cannot save product"})
			return
		}

		c.JSON(201, p)
	})

	router.PUT("/api/products/:id", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(400, gin.H{"error": "Invalid product ID"})
			return
		}

		var input Product
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": "Enter a name and a non-negative integer price"})
			return
		}
		input.Name = strings.TrimSpace(input.Name)
		if input.Name == "" {
			c.JSON(400, gin.H{"error": "plesse send a name of product"})
			return
		}

		var p Product
		if err := db.First(&p, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(404, gin.H{"error": "Product not found"})
			} else {
				c.JSON(500, gin.H{"error": "Cannot read product"})
			}
			return
		}

		p.Name = input.Name
		p.Price = input.Price
		if err := db.Save(&p).Error; err != nil {
			c.JSON(500, gin.H{"error": "Cannot update product"})
			return
		}
		c.JSON(200, p)
	})

	router.DELETE("/api/products/:id", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(400, gin.H{"error": "Invalid product ID"})
			return
		}

		result := db.Delete(&Product{}, id)
		if result.Error != nil {
			c.JSON(500, gin.H{"error": "Cannot delete product"})
			return
		}
		if result.RowsAffected == 0 {
			c.JSON(404, gin.H{"error": "Product not found"})
			return
		}
		c.JSON(200, gin.H{"message": "Product deleted"})
	})
}
