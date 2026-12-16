# Yogures Cremosos — API

Backend en Go para la tienda "Yogures Cremosos": catálogo, pedidos, usuarios, notificaciones y tasa BCV. Es el **núcleo del sistema**: autentica con JWT, valida los pedidos server-side y expone la API que consumen los dos frontends.

## Stack

Go 1.26 · Gin · pgx/pgxpool · jwx (ES256 JWT) · `golang.org/x/time/rate`

## Frontends que consumen esta API

- **Tienda** (Next.js) — repo `yogures-clientes`
- **Panel admin** (SvelteKit) — repo `yogures-admin`

## Rutas

| Método | Ruta | Acceso |
|---|---|---|
| GET | `/api/products` | Público |
| GET | `/exchange-rate` | Público (auto-refresca de dolarapi, máx. cada 6 h) |
| POST/PUT | `/api/clientes/auth/profile` | Cliente |
| GET | `/api/clientes/order` | Cliente (solo sus pedidos) |
| GET | `/api/clientes/order/:id` y `/details` | Dueño **o** admin (403 si no) |
| POST | `/api/clientes/order` | Cliente (rate limit 5/min) |
| POST | `/api/clientes/order/:id/paymentReceipt/` | Cliente (rate limit 10/min) |
| GET/POST/PUT | `/api/clientes/notifications` | Cliente |
| GET/POST/PUT | `/api/admin/*` | Admin (`user_role == "admin"`) |
| POST | `/api/admin/exchange-rate` | Admin (fuerza refresco de la tasa) |

## Puesta en marcha

```bash
cp .env.example .env   # completar
go run ./cmd           # http://localhost:8080
```

Variables de entorno:

- `DATABASE_URL` — connection string del pooler de Supabase.
- `JWK_CONTENT` — contenido JSON del JWK (recomendado en la nube, secret env) **o** `JWK_PATH` con la ruta al archivo.
- `CORS_ORIGIN_CLIENTES` / `CORS_ORIGIN_ADMIN` — orígenes permitidos (defaults locales `http://localhost:3000` / `http://localhost:5173`).
- `PORT` — puerto HTTP; en Render lo setea la plataforma automáticamente (local/default `8080`).

> Los env se leen **en runtime** (`godotenv` en `main`): `go build ./...` y `go test ./...` no necesitan nada configurado.

## Verificación

```bash
go build ./...
go vet ./...
go test ./...          # tests unitarios sin DB
```

## Despliegue

- CI: `.github/workflows/ci.yml` (build + vet + test en PR y push a `main`).
- Servicios compatibles: Railway, Render, Fly.io (auto-deploy desde el repo). Seteá las env vars de arriba en la plataforma; `JWK_CONTENT` como secret. Dockerfile a agregar cuando se necesite containerización.
- Render: Build Command `go build -o app ./cmd`, Start Command `./app`; configurá `DATABASE_URL`, `JWK_CONTENT` (JSON minificado en una línea como secret env), `CORS_ORIGIN_CLIENTES` y `CORS_ORIGIN_ADMIN`. El server escucha en `$PORT` (Render lo asigna automáticamente).

## Seguridad (resumen)

- **Control de acceso**: órdenes *owner-scoped* (dueño o admin) — `middleware.CanAccessResource`.
- **Inyección**: todas las queries parametrizadas con pgx.
- **Validación de pedidos**: `direction` requerida (≤200), `items` no vacío, `quantity` 1–100, `delivery_date` `YYYY-MM-DD` no pasada, productos existentes y activos.
- **Anti-abuso**: rate limit por usuario (`cookie_user`) en `POST /order`, `/notifications` (5/min) y `/paymentReceipt/` (10/min).
- **Headers**: `middleware.SecurityHeadersMiddleware` (nosniff, frame, HSTS, `Cache-Control: no-store`).
- **CORS**: orígenes por env; sin wildcard de subdominios (los previews de Vercel requieren agregar su dominio a `CORS_ORIGIN_*`).

## Contrato OpenAPI

`openapi/admin-openapi.yml` y `openapi/client-openapi.yml` documentan los endpoints reales del router (`cmd/main.go`) con las formas de los modelos Go. Mantenerlos al día si cambiás rutas o modelos.