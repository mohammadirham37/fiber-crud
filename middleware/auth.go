package middleware

import (
	"fiber-crud/database"

	"github.com/gofiber/fiber/v2"
)

// RequireAuth memblokir akses jika belum login (mirip middleware 'auth' Laravel).
// Jika tidak ada user_id di session, redirect ke /login.
func RequireAuth(c *fiber.Ctx) error {
	sess, err := database.Store.Get(c)
	if err != nil {
		return c.Redirect("/login")
	}

	if sess.Get("user_id") == nil {
		return c.Redirect("/login")
	}

	return c.Next()
}
