# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go run main.go        # Run the server (listens on :3000)
go build              # Compile
go mod tidy           # Sync/clean dependencies after import changes
go vet ./...          # Static analysis
```

There are no tests in this repo. The server requires a running MySQL instance.

## Database setup

The DSN is hardcoded in [database/database.go:15](database/database.go#L15): connects as `root` (no password) to `127.0.0.1:3306`, database `fiber_crud`. The database must exist before starting; tables are created automatically via GORM `AutoMigrate` in [main.go:17](main.go#L17). Changing DB credentials means editing that DSN string directly — there is no env-var or config loading.

## Architecture

A Laravel-style MVC CRUD app on Go Fiber v2 + GORM (MySQL), server-rendered with the Fiber HTML template engine. The code comments are in Indonesian and explicitly map each piece to its Laravel equivalent (e.g. `database.DB.Find` ≈ `Product::all()`).

Request flow: [main.go](main.go) wires everything (DB connect → migrate → template engine → routes), [routes/web.go](routes/web.go) maps URLs to controller funcs under the `/products` group, and [controllers/product_controller.go](controllers/product_controller.go) holds the handlers. There is no service layer — controllers talk to GORM directly through the package-global `database.DB`.

Key conventions:
- **Global DB handle**: `database.DB` (a `*gorm.DB`) is a package-level var set by `database.Connect()`. All data access goes through it; there is no dependency injection.
- **Mutations use GET, not REST verbs**: edit/update/delete are reached via `GET /products/delete/:id` and `POST /products/update/:id` (see [routes/web.go](routes/web.go)). This is intentional to keep the HTML forms/links simple — match this pattern when adding routes rather than introducing PUT/DELETE.
- **Views**: templates live in `views/`, rendered with `c.Render("products/<name>", data, "layouts/main")`. `layouts/main.html` is the shared shell with a `{{embed}}` slot; pages are in `views/products/`. Bootstrap 5 is loaded via CDN.
- **Models**: GORM models embed `gorm.Model` (gives ID, CreatedAt, UpdatedAt, soft-delete DeletedAt). Field-level DB constraints are set with struct tags. Adding a model means defining it in `models/` and registering it in the `AutoMigrate` call in [main.go](main.go).

## Adding a new entity (the established pattern)

1. Define the struct in `models/` embedding `gorm.Model`.
2. Add it to `database.DB.AutoMigrate(...)` in [main.go](main.go).
3. Add controller funcs in `controllers/` using the global `database.DB`.
4. Register routes in `routes/web.go` under a new `app.Group(...)`.
5. Add templates under `views/<entity>/` rendered against `layouts/main`.
