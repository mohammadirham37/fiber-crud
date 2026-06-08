package controllers

import (
	"fiber-crud/database"
	"fiber-crud/models"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// Menampilkan semua user (GET)
func UserIndex(c *fiber.Ctx) error {
	var users []models.User
	database.DB.Find(&users) // Mirip User::all()

	return c.Render("users/index", fiber.Map{
		"Users": users,
	}, "layouts/main")
}

// Menampilkan form tambah user (GET)
func UserCreate(c *fiber.Ctx) error {
	return c.Render("users/create", fiber.Map{}, "layouts/main")
}

// Menyimpan user baru (POST)
func UserStore(c *fiber.Ctx) error {
	name := c.FormValue("name")
	email := c.FormValue("email")
	password := c.FormValue("password")

	if name == "" || email == "" || password == "" {
		return c.Render("users/create", fiber.Map{
			"Error": "Semua field wajib diisi.",
			"Name":  name,
			"Email": email,
		}, "layouts/main")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	user := models.User{Name: name, Email: email, Password: string(hash)}
	database.DB.Create(&user)
	return c.Redirect("/users")
}

// Menampilkan form edit user (GET)
func UserEdit(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	database.DB.First(&user, id) // Mirip User::find($id)
	if user.ID == 0 {
		return c.Status(404).SendString("User tidak ditemukan")
	}

	return c.Render("users/edit", fiber.Map{
		"User": user,
	}, "layouts/main")
}

// Mengupdate user (POST). Password kosong = tidak diubah.
func UserUpdate(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	database.DB.First(&user, id)
	if user.ID == 0 {
		return c.Status(404).SendString("User tidak ditemukan")
	}

	user.Name = c.FormValue("name")
	user.Email = c.FormValue("email")

	// Hanya re-hash jika password baru diisi
	if password := c.FormValue("password"); password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		user.Password = string(hash)
	}

	database.DB.Save(&user)
	return c.Redirect("/users")
}

// Menghapus user (GET)
func UserDelete(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	database.DB.Delete(&user, id) // Mirip User::destroy($id)
	return c.Redirect("/users")
}
