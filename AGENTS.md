# AGENTS.md

"Yogures Cremosos" backend — Go 1.26 API (module `yogurt-backend`): Gin + `pgx`/pgxpool + `jwx` (ES256 JWT). Entry `cmd/main.go`; per-domain packages under `internal/<domain>/` as `{handler,store,model}.go`. Runs on `:8080`. This is its own git repo (`yogures-backend`); the two frontends are separate repos.

## Commands

- `go run ./cmd` (dev), `go test ./...` (DB-free unit tests: access control + rate limit in `middleware`, `slugify` in `product`, dolarapi decode + throttle in `exchange_rate`, delivery-date validation in `order`). `go build ./...` / `go vet ./...` are fast checks that need no env.
- `.github/workflows/ci.yml` (build/vet/test) for deployment.

## Key gotchas

- **Env is runtime-only**: `cmd/main.go` loads `backend/.env` via godotenv and aborts without `DATABASE_URL` (Supabase pooler) and without `JWK_CONTENT` (JWK JSON as env var, recommended) **or** `JWK_PATH` (path to `keys/private-key.json`, local). `go build`/`go vet`/`go test` compile and run with no env; only `go run ./cmd` needs those vars.
- **Auth flow**: no login route — the frontends log in via Supabase Auth and store the access token in a `jwt` cookie and send it as `Authorization: Bearer <token>` for browser fetches across domains (`JWTAuthMiddleware` accepts the Bearer header first, `jwt` cookie as fallback; ES256 JWT; must contain `user_role` claim for admin). Admin routes require `user_role == "admin"` (`internal/middleware/middleware.go`). Order reads (`GET /api/clientes/order/:orderId` and `/details`) are owner-scoped via `middleware.CanAccessResource`: allowed if the order's `user_id` matches `cookie_user` **or** `cookie_role == "admin"`, otherwise 403. Only `GET /api/products` and `GET /exchange-rate` are unauthenticated.
- **Exchange rate**: `GET /exchange-rate` is read-only and auto-refreshes from `https://ve.dolarapi.com/v1/dolares/oficial` at most every 6h (in-memory throttle in `handler.go` — resets on restart, so it fetches on the first request after a deploy); `POST /api/admin/exchange-rate` (admin-only) forces a refresh. A row is inserted only when `fechaActualizacion` differs from the last `update_date` in the `exchange_rate` table; on API failure it logs and still serves the DB rows.
- **Order validation is server-side**: `direction` required (max 200), `items` non-empty with `quantity` 1–100 per item, `delivery_date` must parse as `YYYY-MM-DD` (parsed in local tz) and not be in the past, and every `product_id` must exist and be active. `CreateOrder` needs `productStore` (injected in `main.go`).
- **Prices are stored in USD**: `products.price` and `orders_details.price` (total per line: unit price × quantity) are dollars; both frontends show USD + the Bs equivalent using the latest `GET /exchange-rate` row. `func_create_order` copies the USD product price as-is; don't re-divide it.
- **Rate limiting**: `middleware.RateLimitMiddleware` (per-min, keyed by `cookie_user`/IP, token bucket, in-memory per process) applies to `POST /api/clientes/order` and `/notifications` (5/min) and `POST /order/:orderId/paymentReceipt/` (10/min). 429 on overflow.
- **Security headers**: `middleware.SecurityHeadersMiddleware` global (nosniff, X-Frame-Options, Referrer-Policy, Permissions-Policy, HSTS, `Cache-Control: no-store`).
- **CORS**: origins from `CORS_ORIGIN_CLIENTES` / `CORS_ORIGIN_ADMIN` (fallback `http://localhost:3000` / `http://localhost:5173`). Exact-match — Vercel preview domains must be added explicitly.
- **Notifications are split by audience**: the Supabase `notifications` table has an `audience` text column (`admin` / `client`, default `client`). Client routes filter `user_id = cookie_user AND audience = 'client'`; admin routes filter `audience = 'admin'`, so an admin who also buys as a client doesn't get internal order notifications in the storefront (or client ones in the panel).
- **OpenAPI specs reflect the real router**: `openapi/admin-openapi.yml` and `client-openapi.yml` match the paths in `cmd/main.go` and the JSON shapes of the Go models. If you change a route or model, update the matching spec (they are the contract docs, not the source of truth for behavior — the code is).
- **Spanish vs English**: Go code uses English identifiers and response messages; UI-facing text (in the frontends) is Spanish.
- Supabase creds live in gitignored `.env`; `keys/` is gitignored (don't commit the JWK).

## Tests

Real, DB-free unit tests only. `go test ./...` should always pass — run it after touching middleware, order validation, exchange_rate, or product slugify.