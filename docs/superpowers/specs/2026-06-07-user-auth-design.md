# Design: User CRUD + Login/Register

**Date:** 2026-06-07
**Status:** Approved

## Goal

Add user management (CRUD) and authentication (register, login, logout) to the
Laravel-style Fiber + GORM CRUD app. After this work, the app requires login to
reach any data-management page.

## Decisions

- **Session management:** Fiber cookie-session (in-memory store), Laravel-like.
- **Route protection:** ALL existing routes (`/products`, `/jenis-produk`) plus
  the new `/users` routes require login. Guests are redirected to `/login`.
- **Roles:** None. Every logged-in user has equal access (YAGNI).

## Components

### 1. Model — `models/user.go`

```go
type User struct {
    gorm.Model
    Name     string `gorm:"type:varchar(255);not null"`
    Email    string `gorm:"type:varchar(255);uniqueIndex;not null"`
    Password string `gorm:"type:varchar(255);not null"` // bcrypt hash
}
```

Registered in the `AutoMigrate(...)` call in `main.go`.

### 2. Dependencies

- `golang.org/x/crypto/bcrypt` — hash and verify passwords (new dependency, added
  via `go mod tidy`).
- `github.com/gofiber/fiber/v2/middleware/session` — ships with Fiber v2, no new
  module. A package-global session `Store` is created and shared (mirrors the
  `database.DB` global convention).

### 3. Session store — `database/session.go` (or similar global)

A package-level `*session.Store` initialized once at startup, analogous to
`database.DB`. Auth controller and middleware read/write sessions through it.

### 4. Auth controller — `controllers/auth_controller.go`

- `RegisterForm` (GET `/register`): render register form.
- `Register` (POST `/register`): parse form, validate required fields, ensure
  email is unique, bcrypt-hash password, create user, redirect to `/login`.
- `LoginForm` (GET `/login`): render login form.
- `Login` (POST `/login`): find user by email, `bcrypt.CompareHashAndPassword`;
  on success store user ID in session and redirect to `/products`; on failure
  re-render form with an `Error` message.
- `Logout` (GET `/logout`): destroy session, redirect to `/login`.

Validation/auth errors re-render the relevant form with an `Error` string passed
to the template.

### 5. Middleware — `middleware/auth.go`

`RequireAuth(c *fiber.Ctx) error` reads the session; if no user ID is present it
redirects to `/login`, otherwise calls `c.Next()`. Applied to the `/products`,
`/jenis-produk`, and `/users` route groups.

### 6. User CRUD — `controllers/user_controller.go`

Follows the established 6-handler pattern (Index/Create/Store/Edit/Update/Delete)
under `/users`, mirroring the product controller:

- Store/Update bcrypt-hash the password before saving.
- The list view never displays the password hash.
- On edit, a blank password field keeps the existing password (only re-hash when
  a new password is provided).

### 7. Routes — `routes/web.go`

- Public: `GET/POST /register`, `GET/POST /login`, `GET /logout`.
- Protected (wrapped with `RequireAuth`): existing `/products`, `/jenis-produk`,
  and new `/users`.
- The existing `/` → `/products` redirect stays; guests hitting it bounce to
  `/login` via the middleware.

### 8. Views

- `views/auth/login.html`, `views/auth/register.html` — Bootstrap card forms,
  rendered against `layouts/main`, showing an error alert when `Error` is set and
  cross-linking to each other.
- `views/users/{index,create,edit}.html` — mirror the product views; no password
  column in the list, password input optional on edit.
- `views/layouts/main.html` — add a "Users" nav link and a "Logout" link.

## Error handling

- Duplicate email on register → re-render register form with error.
- Missing required fields → re-render form with error.
- Wrong email/password on login → re-render login form with generic error.
- Accessing protected route while logged out → redirect to `/login`.

## Out of scope (YAGNI)

- Roles / authorization levels.
- Persistent session store (in-memory is acceptable; sessions reset on restart,
  consistent with the app's hardcoded-DSN dev simplicity).
- Email verification, password reset, "remember me".

## Testing

No automated tests exist in this repo (per CLAUDE.md). Verification is manual:
build with `go build`, run `go run main.go`, and exercise register → login →
CRUD users → logout → confirm guest redirect.
