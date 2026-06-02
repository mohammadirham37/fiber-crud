package routes

import (
	"fiber-crud/controllers"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	// Grouping mirip Route::prefix('products')->group()
	product := app.Group("/products")

	product.Get("/", controllers.ProductIndex)
	product.Get("/create", controllers.ProductCreate)
	product.Post("/", controllers.ProductStore)
	product.Get("/edit/:id", controllers.ProductEdit)
	product.Post("/update/:id", controllers.ProductUpdate)
	product.Get("/delete/:id", controllers.ProductDelete)
}
