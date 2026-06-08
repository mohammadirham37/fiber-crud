package database

import "github.com/gofiber/fiber/v2/middleware/session"

// Store adalah penyimpan session global (mirip driver session di Laravel).
// Default-nya in-memory, jadi session ter-reset saat server restart.
var Store *session.Store

// ConnectSession menginisialisasi session store. Dipanggil sekali saat startup.
func ConnectSession() {
	Store = session.New()
}
