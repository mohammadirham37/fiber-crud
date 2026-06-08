package controllers

import (
	"fiber-crud/database"
	"fiber-crud/models"

	"github.com/gofiber/fiber/v2"
)

// Menampilkan semua data (GET)
func ProductIndex(c *fiber.Ctx) error {
	var products []models.Product
	database.DB.Preload("JenisProduk").Find(&products) // Mirip Product::with('jenisProduk')->get()

	return c.Render("products/index", fiber.Map{
		"Products": products,
	}, "layouts/main")
}

// Menampilkan form tambah (GET)
func ProductCreate(c *fiber.Ctx) error {
	var jenisList []models.JenisProduk
	database.DB.Find(&jenisList) // Data untuk dropdown pilihan jenis

	return c.Render("products/create", fiber.Map{
		"JenisList": jenisList,
	}, "layouts/main")
}

// Menyimpan data (POST)
func ProductStore(c *fiber.Ctx) error {
	product := new(models.Product)

	// Parsing data dari form (mirip $request->all())
	if err := c.BodyParser(product); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	database.DB.Create(&product) // Mirip Product::create()
	return c.Redirect("/products")
}

// Menampilkan form edit (GET)
func ProductEdit(c *fiber.Ctx) error {
	id := c.Params("id")
	var product models.Product

	database.DB.First(&product, id) // Mirip Product::find($id)

	if product.ID == 0 {
		return c.Status(404).SendString("Produk tidak ditemukan")
	}

	var jenisList []models.JenisProduk
	database.DB.Find(&jenisList) // Data untuk dropdown pilihan jenis

	return c.Render("products/edit", fiber.Map{
		"Product":   product,
		"JenisList": jenisList,
	}, "layouts/main")
}

// Mengupdate data (POST)
func ProductUpdate(c *fiber.Ctx) error {
	id := c.Params("id")
	var product models.Product

	database.DB.First(&product, id)

	if err := c.BodyParser(&product); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	database.DB.Save(&product) // Mirip $product->save()
	return c.Redirect("/products")
}

// Menghapus data
func ProductDelete(c *fiber.Ctx) error {
	id := c.Params("id")
	var product models.Product

	database.DB.Delete(&product, id) // Mirip Product::destroy($id)
	return c.Redirect("/products")
}
