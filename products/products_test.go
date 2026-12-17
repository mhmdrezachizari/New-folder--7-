package products_test

import (
	"encoding/json"
	"gin-example/products"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T, path string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Dialector{DriverName: "sqlite", DSN: path}, &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&products.Product{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestUpdateAndDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openTestDB(t, filepath.Join(t.TempDir(), "test.db"))
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	router := gin.New()
	products.Register(router, db)
	p := products.Product{Name: "Keyboard", Price: 100, Stock: 10}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string, status int) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("got %d: %s", response.Code, response.Body)
		}
	}
	request("PUT", "/api/products/1", `{"id":99,"name":" Mouse ","price":0}`, 200)
	var updated products.Product
	if err := db.First(&updated, p.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Mouse" || updated.Price != 0 || updated.Stock != 10 {
		t.Fatalf("unexpected product: %+v", updated)
	}
	request("PUT", "/api/products/1", `{"name":" ","price":1}`, 400)
	request("PUT", "/api/products/1", `{"name":"Mouse","price":-1}`, 400)
	request("PUT", "/api/products/999", `{"name":"Mouse","price":1}`, 404)
	request("PUT", "/api/products/abc", `{"name":"Mouse","price":1}`, 400)
	request("DELETE", "/api/products/abc", "", 400)
	request("DELETE", "/api/products/1", "", 200)
	request("DELETE", "/api/products/1", "", 404)
	var count int64
	if err := db.Model(&products.Product{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected no products, got %d", count)
	}
}

func TestAddAndList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	path := filepath.Join(t.TempDir(), "test.db")
	db := openTestDB(t, path)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { sqlDB.Close() }()
	router := gin.New()
	products.Register(router, db)
	request := func(method, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/products", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("got %d: %s", response.Code, response.Body)
		}
		return response
	}
	request("POST", `{"name":"Keyboard","price":100}`, 201)
	request("POST", `{"name":" ","price":100}`, 400)
	request("POST", `{"name":"Keyboard","price":-1}`, 400)
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTestDB(t, path)
	sqlDB, err = db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	router = gin.New()
	products.Register(router, db)
	response := request("GET", "", 200)
	var items []products.Product
	if err := json.Unmarshal(response.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "Keyboard" || items[0].Price != 100 {
		t.Fatalf("unexpected products: %+v", items)
	}
}
