package main

import (
	"fiber-crud/database"
	"fiber-crud/models"
	"fiber-crud/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {
	// 1. Inisialisasi Database
	database.Connect()

	// Inisialisasi session store (mirip config session Laravel)
	database.ConnectSession()

	// 2. Auto Migrate GORM (mirip php artisan migrate)
	database.DB.AutoMigrate(&models.JenisProduk{}, &models.Product{})
	// User dimigrasi terpisah agar tidak terpengaruh error migrasi tabel lain
	database.DB.AutoMigrate(&models.User{})

	// 3. Setup Template Engine
	engine := html.New("./views", ".html")

	// 4. Inisialisasi Fiber
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// 5. Setup Routes
	routes.Setup(app)

	// Route default redirect ke /products
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/products")
	})

	// 6. Jalankan server (mirip php artisan serve)
	app.Listen(":3000")
}
