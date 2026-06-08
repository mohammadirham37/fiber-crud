package controllers

import (
	"fiber-crud/database"
	"fiber-crud/models"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// Menampilkan form register (GET)
func RegisterForm(c *fiber.Ctx) error {
	return c.Render("auth/register", fiber.Map{}, "layouts/main")
}

// Memproses register (POST)
func Register(c *fiber.Ctx) error {
	name := c.FormValue("name")
	email := c.FormValue("email")
	password := c.FormValue("password")

	// Validasi field wajib
	if name == "" || email == "" || password == "" {
		return c.Render("auth/register", fiber.Map{
			"Error": "Semua field wajib diisi.",
			"Name":  name,
			"Email": email,
		}, "layouts/main")
	}

	// Cek email unik (mirip unique:users di Laravel)
	var existing models.User
	database.DB.Where("email = ?", email).First(&existing)
	if existing.ID != 0 {
		return c.Render("auth/register", fiber.Map{
			"Error": "Email sudah terdaftar.",
			"Name":  name,
			"Email": email,
		}, "layouts/main")
	}

	// Hash password dengan bcrypt
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	user := models.User{Name: name, Email: email, Password: string(hash)}
	database.DB.Create(&user)

	return c.Redirect("/login")
}

// Menampilkan form login (GET)
func LoginForm(c *fiber.Ctx) error {
	return c.Render("auth/login", fiber.Map{}, "layouts/main")
}

// Memproses login (POST)
func Login(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	var user models.User
	database.DB.Where("email = ?", email).First(&user)

	// User tidak ditemukan atau password salah -> pesan generik
	if user.ID == 0 || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return c.Render("auth/login", fiber.Map{
			"Error": "Email atau password salah.",
			"Email": email,
		}, "layouts/main")
	}

	// Simpan user_id di session
	sess, err := database.Store.Get(c)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	sess.Set("user_id", user.ID)
	if err := sess.Save(); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	return c.Redirect("/products")
}

// Logout: hapus session (GET)
func Logout(c *fiber.Ctx) error {
	sess, err := database.Store.Get(c)
	if err == nil {
		sess.Destroy()
	}
	return c.Redirect("/login")
}
