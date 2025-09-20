package main

import (
	"time"

	"xpanca/controller"
	"xpanca/database"
	"xpanca/models"
	"xpanca/repository"
	"xpanca/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Connect DB & migrate
	database.ConnectDB()
	models.MigrateProduct(database.DB)

	// repo, service, controller
	repoProduct := repository.NewProductRepository(database.DB)
	serviceProduct := service.NewProductService(repoProduct)
	controllerProduct := controller.NewProductController(serviceProduct)

	router := gin.Default()

	// CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:7080", "*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Static files
	router.Static("/static", "./static")   // <-- untuk css/js bootstrap
	router.Static("/uploads", "./uploads") // <-- untuk gambar produk
	router.StaticFile("/detail.html", "./templates/detail.html")

	// template for web
	router.LoadHTMLGlob("templates/*")

	// halaman web
	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})
	router.GET("/detail", func(c *gin.Context) {
    c.HTML(200, "detail.html", nil)
	})


	// API
	router.GET("/products", controllerProduct.GetAll)
	router.GET("/products/:id", controllerProduct.GetByID)
	router.POST("/products", controllerProduct.Create)
	router.PUT("/products/:id", controllerProduct.Update)
	router.DELETE("/products/:id", controllerProduct.Delete)

	// running server
	router.Run(":7080")
}
