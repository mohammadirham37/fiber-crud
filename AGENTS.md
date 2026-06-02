# AGENTS.md

## Commands

```bash
go run main.go        # Run server (listens on :3000)
go build              # Compile
go mod tidy           # Sync dependencies after import changes
go vet ./...          # Static analysis
```

No tests exist in this repo. No test framework is configured.

## Prerequisites

- MySQL must be running on `127.0.0.1:3306` with a database named `fiber_crud`.
- DSN is hardcoded in `database/database.go:15` as `root:@tcp(...)` (root, no password). No env-var or config file loading.
- Tables are auto-created via GORM `AutoMigrate` in `main.go:17` — no manual migrations needed.

## Architecture

MVC CRUD app: Go Fiber v2 + GORM (MySQL), server-rendered HTML templates.

- `main.go` — wires everything: DB connect, auto-migrate, template engine, routes.
- `routes/web.go` — URL → controller mapping under `/products` group.
- `controllers/product_controller.go` — handlers; talks to GORM directly via global `database.DB`.
- `models/product.go` — GORM model structs embedding `gorm.Model`.
- `database/database.go` — exposes package-level `var DB *gorm.DB`.
- `views/` — HTML templates. `views/layouts/main.html` is the shared layout; pages in `views/products/`. Bootstrap 5 via CDN.
- Render call pattern: `c.Render("products/<name>", fiber.Map{...}, "layouts/main")`.

No service layer, no dependency injection — controllers use `database.DB` directly.

## Conventions

- **Non-RESTful mutations**: delete uses `GET /products/delete/:id`, update uses `POST /products/update/:id`. Do not introduce PUT/DELETE — this keeps HTML forms/links simple. Match this pattern when adding routes.
- **Code comments are in Indonesian**, with Laravel-equivalent analogies (e.g. `database.DB.Find` ≈ `Product::all()`).
- **Models** embed `gorm.Model` (ID, CreatedAt, UpdatedAt, soft-delete DeletedAt). DB constraints set via struct tags.

## Adding a new entity

1. Define struct in `models/` embedding `gorm.Model`.
2. Register it in `database.DB.AutoMigrate(...)` in `main.go`.
3. Add controller funcs in `controllers/` using `database.DB`.
4. Register routes in `routes/web.go` under a new `app.Group(...)`.
5. Add templates under `views/<entity>/` rendered against `layouts/main`.
