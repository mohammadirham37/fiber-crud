package routes

import (
	"fiber-crud/controllers"
	"fiber-crud/middleware"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	// Route publik untuk autentikasi (tanpa middleware)
	app.Get("/register", controllers.RegisterForm)
	app.Post("/register", controllers.Register)
	app.Get("/login", controllers.LoginForm)
	app.Post("/login", controllers.Login)
	app.Get("/logout", controllers.Logout)

	// Grouping mirip Route::prefix('products')->group() + middleware auth
	product := app.Group("/products", middleware.RequireAuth)

	product.Get("/", controllers.ProductIndex)
	product.Get("/create", controllers.ProductCreate)
	product.Post("/", controllers.ProductStore)
	product.Get("/edit/:id", controllers.ProductEdit)
	product.Post("/update/:id", controllers.ProductUpdate)
	product.Get("/delete/:id", controllers.ProductDelete)

	// Grouping mirip Route::prefix('jenis-produk')->group() + middleware auth
	jenis := app.Group("/jenis-produk", middleware.RequireAuth)

	jenis.Get("/", controllers.JenisProdukIndex)
	jenis.Get("/create", controllers.JenisProdukCreate)
	jenis.Post("/", controllers.JenisProdukStore)
	jenis.Get("/edit/:id", controllers.JenisProdukEdit)
	jenis.Post("/update/:id", controllers.JenisProdukUpdate)
	jenis.Get("/delete/:id", controllers.JenisProdukDelete)

	// Grouping mirip Route::prefix('users')->group() + middleware auth
	user := app.Group("/users", middleware.RequireAuth)

	user.Get("/", controllers.UserIndex)
	user.Get("/create", controllers.UserCreate)
	user.Post("/", controllers.UserStore)
	user.Get("/edit/:id", controllers.UserEdit)
	user.Post("/update/:id", controllers.UserUpdate)
	user.Get("/delete/:id", controllers.UserDelete)
}
