# Shop Project - REST API

A production-ready Go REST API for an e-commerce shop built with clean architecture, featuring authentication, products, cart, orders, and file uploads.

## Features

- **Authentication** — JWT access/refresh tokens, registration, login, logout
- **Products** — CRUD, categories, images, full-text search with PostgreSQL tsvector
- **Cart** — Add/update/remove items, stock validation
- **Orders** — Create from cart, atomic transactions with stock decrement
- **File Upload** — Local or S3 storage for product images
- **Search** — Full-text search with ranking, filters (category, price range)
- **Pagination** — Consistent pagination across all list endpoints
- **Swagger/OpenAPI** — Auto-generated API docs

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Go 1.21+ |
| Framework | Gin (HTTP) |
| Database | PostgreSQL + GORM |
| Auth | JWT (golang-jwt) |
| Logging | zerolog |
| Config | Viper (env + yaml) |
| Docs | swaggo (Swagger) |
| Storage | Local / AWS S3 |

## Project Structure

```
.
├── cmd/
│   └── api/                 # Application entry point
├── internal/
│   ├── config/              # Configuration loading
│   ├── database/            # DB connection & migration
│   ├── logger/              # Structured logging
│   ├── models/              # GORM models (User, Product, Order, Cart...)
│   ├── dto/                 # Request/Response DTOs
│   ├── repositories/        # Data access layer (interfaces + impl)
│   ├── services/            # Business logic layer
│   ├── Server/              # HTTP routing & middleware
│   ├── interfaces/          # Service interfaces
│   ├── providers/           # External providers (S3, etc.)
│   ├── Events/              # Event publishing
│   └── utils/               # Helpers (password, JWT, pagination)
├── configs/                 # YAML config files
└── go.mod / go.sum
```

## Architecture

```
HTTP Request
     │
     ▼
┌─────────────┐
│   Gin       │  ← Routes, Middleware (Auth, Logger, Recovery)
│   Router    │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Handlers   │  ← Bind DTOs, Call Services, Return Responses
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Services   │  ← Business Logic, Transactions, Orchestration
│  (Interfaces)│
└──────┬──────┘
       │
       ▼
┌─────────────┐
│Repositories │  ← Data Access (GORM), Query Building
│  (Interfaces)│
└──────┬──────┘
       │
       ▼
   PostgreSQL
```

**Key Principles:**
- **Dependency Inversion** — Services depend on repository interfaces
- **Transaction Control** — Services own `db.Transaction()`, repos accept `tx *gorm.DB`
- **Single Responsibility** — Each service handles one domain

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- (Optional) AWS account for S3

### Configuration

Copy and edit config:

```bash
cp configs/config.example.yaml configs/config.yaml
```

Required environment variables:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=shop_db
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-super-secret-key
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# Server
SERVER_PORT=8080
GIN_MODE=debug

# Upload (local or s3)
UPLOAD_PROVIDER=local
UPLOAD_PATH=./uploads

# AWS (if using S3)
AWS_REGION=us-east-1
AWS_ACCESS_KEY=...
AWS_SECRET_KEY=...
AWS_BUCKET=your-bucket
```

### Database Setup

Run migrations (auto-migrate on startup) or manually:

```sql
-- Enable full-text search extension
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- The app will auto-create tables via GORM AutoMigrate
```

For product search, ensure `search_vector` column + GIN index exist (see migration in `internal/database/`).

### Run Locally

```bash
# Install dependencies
go mod download

# Run server
go run cmd/api/main.go

# Server starts at http://localhost:8080
# Swagger UI at http://localhost:8080/swagger/index.html
```

### Generate Swagger Docs

```bash
# Install swag
go install github.com/swaggo/swag/cmd/swag@latest

# Generate
swag init -g cmd/api/main.go -o docs
```

## API Endpoints

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login (returns access + refresh token) |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | Invalidate refresh token |

### Products
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/products` | List products (paginated) |
| GET | `/api/v1/products/search` | Full-text search with filters |
| GET | `/api/v1/products/:id` | Get product by ID |
| POST | `/api/v1/products` | Create product (auth) |
| PUT | `/api/v1/products/:id` | Update product (auth) |
| DELETE | `/api/v1/products/:id` | Delete product (auth) |
| POST | `/api/v1/products/:id/images` | Upload product image (auth) |

### Categories
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/categories` | List categories |
| POST | `/api/v1/categories` | Create category (auth) |
| PUT | `/api/v1/categories/:id` | Update category (auth) |
| DELETE | `/api/v1/categories/:id` | Delete category (auth) |

### Cart
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/cart` | Get user's cart |
| POST | `/api/v1/cart` | Add item to cart |
| PUT | `/api/v1/cart/:itemId` | Update cart item quantity |
| DELETE | `/api/v1/cart/:itemId` | Remove item from cart |

### Orders
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/orders` | List user's orders (paginated) |
| GET | `/api/v1/orders/:id` | Get order details |
| POST | `/api/v1/orders` | Create order from cart (atomic) |
| PUT | `/api/v1/orders/:id/status` | Update order status (auth/admin) |

### Users
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/users/profile` | Get current user profile |
| PUT | `/api/v1/users/profile` | Update profile |

## Search Usage

```bash
# Basic search
GET /api/v1/products/search?q=laptop

# With filters
GET /api/v1/products/search?q=phone&category_id=1&min_price=100&max_price=1000&page=1&limit=20

# Response includes rank (relevance score)
{
  "data": [
    {
      "product": { ... },
      "rank": 0.85
    }
  ],
  "pagination": { "page": 1, "limit": 20, "total": 45, "total_pages": 3 }
}
```

## Transaction Example (Create Order)

```go
// OrderService.CreateOrder(userID)
err := o.db.Transaction(func(tx *gorm.DB) error {
    cart := o.cartRepo.GetWithItems(tx, userID)
    // Validate stock, build order items
    for item := range cart.Items {
        o.productRepo.UpdateProductWithTx(tx, product) // decrement stock
    }
    o.orderRepo.Create(tx, order)
    o.orderRepo.CreateItems(tx, items)
    o.cartRepo.ClearItems(tx, cart.ID)
    return nil
})
// Automatic rollback on any error
```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Deployment

### Docker (example)

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/server .
COPY --from=builder /app/configs ./configs
CMD ["./server"]
```

### Environment-Specific Configs

- `configs/config.development.yaml`
- `configs/config.production.yaml`

Load via `CONFIG_ENV=production`

## License

Apache 2.0 — See [LICENSE](LICENSE)

## Contact

**Mohamad Mahdi Zarei**  
Email: zarym0142@gmail.com  
Telegram: [@Mohamad_Zarei](https://t.me/Mohamad_Zarei)