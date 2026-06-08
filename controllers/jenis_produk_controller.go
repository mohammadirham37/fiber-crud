package controllers

import (
	"fiber-crud/database"
	"fiber-crud/models"

	"github.com/gofiber/fiber/v2"
)

// Menampilkan semua data (GET)
func JenisProdukIndex(c *fiber.Ctx) error {
	var jenisList []models.JenisProduk
	database.DB.Find(&jenisList) // Mirip JenisProduk::all()

	return c.Render("jenis-produk/index", fiber.Map{
		"JenisList": jenisList,
	}, "layouts/main")
}

// Menampilkan form tambah (GET)
func JenisProdukCreate(c *fiber.Ctx) error {
	return c.Render("jenis-produk/create", fiber.Map{}, "layouts/main")
}

// Menyimpan data (POST)
func JenisProdukStore(c *fiber.Ctx) error {
	jenis := new(models.JenisProduk)

	// Parsing data dari form (mirip $request->all())
	if err := c.BodyParser(jenis); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	database.DB.Create(&jenis) // Mirip JenisProduk::create()
	return c.Redirect("/jenis-produk")
}

// Menampilkan form edit (GET)
func JenisProdukEdit(c *fiber.Ctx) error {
	id := c.Params("id")
	var jenis models.JenisProduk

	database.DB.First(&jenis, id) // Mirip JenisProduk::find($id)

	if jenis.ID == 0 {
		return c.Status(404).SendString("Jenis produk tidak ditemukan")
	}

	return c.Render("jenis-produk/edit", fiber.Map{
		"Jenis": jenis,
	}, "layouts/main")
}

// Mengupdate data (POST)
func JenisProdukUpdate(c *fiber.Ctx) error {
	id := c.Params("id")
	var jenis models.JenisProduk

	database.DB.First(&jenis, id)

	if err := c.BodyParser(&jenis); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	database.DB.Save(&jenis) // Mirip $jenis->save()
	return c.Redirect("/jenis-produk")
}

// Menghapus data
func JenisProdukDelete(c *fiber.Ctx) error {
	id := c.Params("id")
	var jenis models.JenisProduk

	database.DB.Delete(&jenis, id) // Mirip JenisProduk::destroy($id)
	return c.Redirect("/jenis-produk")
}
