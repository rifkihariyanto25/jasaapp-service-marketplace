# JasaApp: Service Marketplace

A web-based service marketplace that connects users with professional service providers. Built with **Golang (Gin + GORM)** as the backend and **React + Vite** as the frontend.

---

## Tech Stack

| Layer       | Technology                   |
| ----------- | ---------------------------- |
| Backend     | Go, Gin, GORM                |
| Database    | PostgreSQL                   |
| Auth        | JWT (golang-jwt/jwt/v5)      |
| Frontend    | React 19, Vite, Tailwind CSS |
| HTTP Client | Axios                        |
| Routing     | React Router DOM v7          |

---

## Features

- **Authentication**: Register and log in with JWT, with `user` / `provider` roles
- **Service Marketplace**: Create, edit, delete, and search services by category
- **Booking**: Booking system that keeps a provider from being booked for two jobs at the same time, across all their services
- **Review**: 1 to 5 star ratings and comments (only for completed bookings)
- **Payment**: Transaction records with `pending / success / failed` status
- **Dashboard**: A central page for bookings, payments, and services
- **Opening hours**: Providers set opening hours per service, and customers pick from the free start times

---

## Project Structure

```
jasaapp/
├── main.go
├── .env.example
├── config/
│   ├── database.go        # PostgreSQL connection + AutoMigrate
│   └── env.go             # Load .env file
├── models/                # GORM model structs
│   ├── user.go
│   ├── service.go
│   ├── booking.go
│   ├── review.go
│   └── payment.go
├── repository/            # Data access layer
│   ├── user_repository.go
│   ├── service_repository.go
│   └── booking_repository.go
├── services/              # Business logic
│   ├── user_service.go
│   ├── service_service.go
│   └── booking_service.go
├── controllers/           # HTTP handlers
│   ├── auth_controller.go
│   ├── user_controller.go
│   ├── service_controller.go
│   ├── booking_controller.go
│   ├── review_controller.go
│   └── payment_controller.go
├── middleware/
│   └── auth_middleware.go # JWT validator + role guard
├── routes/
│   └── routes.go
├── utils/
│   ├── jwt.go             # Generate & validate token
│   ├── login_limiter.go   # Failed login limit
│   ├── response.go        # Standard JSON response
│   └── validator.go       # Input helpers
└── frontend/              # React + Vite SPA
    ├── src/
    │   ├── api/           # Axios API layer
    │   ├── components/    # Navbar, ServiceCard, BookingModal, etc.
    │   ├── context/       # AuthContext (JWT state)
    │   ├── pages/         # Home, Login, Register, Dashboard, etc.
    │   └── utils/         # helpers (rupiah format, dates, etc.)
    └── vite.config.js
```

---

## Installation & Running

### Prerequisites

- Go 1.22+
- Node.js 20.19+ or 22.12+
- PostgreSQL 15+

### 1. Clone the repository

```bash
git clone https://github.com/rifkihariyanto25/jasaapp-service-marketplace.git
cd jasaapp-service-marketplace
```

### 2. Set up the environment

```bash
cp .env.example .env
```

Edit `.env`:

```env
APP_ENV=development
PORT=8080
TRUSTED_PROXIES=127.0.0.1,::1

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=jasaapp_db
DB_SSLMODE=disable

JWT_SECRET=
```

The server does not start without a `JWT_SECRET` of at least 32 characters. Generate one with `openssl rand -hex 32`.

### 3. Create the database

```sql
CREATE DATABASE jasaapp_db;
```

### 4. Run the backend

```bash
go run .
```

The server runs at `http://localhost:8080`. Tables are created automatically through AutoMigrate.

### 5. Run the frontend

```bash
cd frontend
npm ci
npm run dev
```

The frontend runs at `http://localhost:5173`

---

## Checks

GitHub Actions runs these on every push to `main` and on pull requests:

```bash
gofmt -l . && go vet ./... && go test ./...
cd frontend && npm run lint && npm run build
```

---

## Deployment

The frontend calls the API at `/api/v1` on its own domain, so serve both from one domain. This example uses Nginx on the same server.

1. Build the backend and run it with your process manager. It reads `.env` from the working directory.

   ```bash
   go build -o jasaapp .
   GIN_MODE=release ./jasaapp
   ```

2. Build the frontend and copy `frontend/dist` to the web root, for example `/var/www/jasaapp`.

   ```bash
   cd frontend && npm ci && npm run build
   ```

3. Point Nginx at both, then add HTTPS, for example with Certbot.

   ```nginx
   server {
       listen 80;
       server_name example.com;
       root /var/www/jasaapp;

       location /api/ {
           proxy_pass http://127.0.0.1:8080;
           proxy_set_header Host $host;
           proxy_set_header X-Forwarded-For $remote_addr;
       }

       location / {
           try_files $uri /index.html;
       }
   }
   ```

Before going live:

- Use a new `JWT_SECRET` and a strong `DB_PASSWORD`, and never commit `.env`.
- Block port `8080` from the internet so all traffic goes through Nginx.
- If Nginx runs on another server, add its IP to `TRUSTED_PROXIES`. Otherwise the login limit sees every visitor as one IP.
- Back up the database before updating. New columns are added when the server starts.

---

## API Reference

### Auth

| Method | Endpoint                | Auth | Body                          |
| ------ | ----------------------- | ---- | ----------------------------- |
| POST   | `/api/v1/auth/register` | -    | `name, email, password, role` |
| POST   | `/api/v1/auth/login`    | -    | `email, password`             |

Login allows 5 failed attempts per IP and email every 15 minutes, then answers `429` with a `Retry-After` header.

### Services

| Method | Endpoint               | Auth | Description                        |
| ------ | ---------------------- | ---- | ---------------------------------- |
| GET    | `/api/v1/services`     | -    | List services, newest first. Query `category`, `search`, `page`, `limit` (default 12, max 50). The response includes `total` |
| GET    | `/api/v1/services/:id` | -    | Service details                    |
| GET    | `/api/v1/services/:id/slots` | - | Start times on `?date=YYYY-MM-DD`, each `available`, `booked` or `past` |
| POST   | `/api/v1/services`     | JWT  | Create a service (`provider` only) |
| PUT    | `/api/v1/services/:id` | JWT  | Edit a service (owner)             |
| DELETE | `/api/v1/services/:id` | JWT  | Delete a service (owner, no active bookings) |
| GET    | `/api/v1/user/services` | JWT | List my services                   |

### Booking

| Method | Endpoint                     | Auth | Description           |
| ------ | ---------------------------- | ---- | --------------------- |
| POST   | `/api/v1/booking`            | JWT  | Create a booking      |
| GET    | `/api/v1/booking`            | JWT  | List my bookings      |
| GET    | `/api/v1/booking/incoming`   | JWT  | List bookings on my services (provider) |
| PUT    | `/api/v1/booking/:id/status` | JWT  | Customer: `cancelled`. Provider: `confirmed`, `completed`, `cancelled` |
| PUT    | `/api/v1/booking/:id/duration` | JWT | Provider changes the estimated duration of an active booking |

### Review

| Method | Endpoint                       | Auth | Description                                     |
| ------ | ------------------------------ | ---- | --------------------------------------- |
| POST   | `/api/v1/reviews`              | JWT  | Create a review (requires a completed booking)  |
| GET    | `/api/v1/services/:id/reviews` | -    | List reviews + average rating                   |

### Payment

| Method | Endpoint           | Auth | Description      |
| ------ | ------------------ | ---- | -------------------- |
| POST   | `/api/v1/payments` | JWT  | Pay a confirmed booking. The amount comes from the booked price |
| GET    | `/api/v1/payments` | JWT  | List my payments |
| PUT    | `/api/v1/payments/:id/status` | JWT | Provider marks a payment `success` or `failed` |

---

## Request Examples

### Register

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Budi Santoso",
    "email": "budi@email.com",
    "password": "rahasia123",
    "role": "provider"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "budi@email.com", "password": "rahasia123"}'
```

### Create a Service (with token)

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{
    "name": "Servis AC",
    "description": "Servis AC split dan window unit",
    "category": "teknologi",
    "price": 150000,
    "duration": 90,
    "hours": [{ "day": 1, "open": "08:00", "close": "17:00" }]
  }'
```

`hours` lists the opening hours in WIB, one entry per day (`0` is Sunday). A `close` of `00:00` means midnight. Without it, the service opens every day from 08:00 to 17:00.

### Create a Booking

```bash
curl -X POST http://localhost:8080/api/v1/booking \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{
    "service_id": 1,
    "booking_date": "2026-03-20",
    "booking_time": "09:00"
  }'
```

Times are in WIB (UTC+7). The duration and price are taken from the service, and `booking_time` must be an available slot.

---

## Frontend Pages

| Page           | URL                  | Access      |
| ----------- | -------------------- | ----------- |
| Home           | `/`                  | Public      |
| Login       | `/login`             | Public      |
| Register    | `/register`          | Public      |
| Service Detail | `/services/:id`      | Public      |
| Add Service    | `/services/create`   | JWT (provider) |
| Edit Service   | `/services/:id/edit` | JWT (owner) |
| Dashboard   | `/dashboard`         | JWT         |

---

## Database Schema

```
users          → id, name, email, password, role, created_at
services       → id, user_id, name, description, category, price, duration, hours (jsonb)
bookings       → id, user_id, service_id, booking_date, booking_time, duration, price, status
reviews        → id, user_id, service_id, rating (1-5), comment
payments       → id, booking_id, amount, status, payment_method
```

---

## Architecture

```
Request → Router (Gin)
            ↓
        Middleware (JWT Auth)
            ↓
        Controller  (HTTP layer)
            ↓
        Service     (Business logic)
            ↓
        Repository  (Data access)
            ↓
        PostgreSQL  (via GORM)
```

---

## Environment Variables

| Variable      | Description       | Default      |
| ------------- | ----------------- | ------------ |
| `PORT`        | Server port       | `8080`       |
| `TRUSTED_PROXIES` | IPs or CIDRs of the reverse proxy, comma separated | `127.0.0.1,::1` |
| `DB_HOST`     | Database host     | `localhost`  |
| `DB_PORT`     | Database port     | `5432`       |
| `DB_USER`     | Database username | `postgres`   |
| `DB_PASSWORD` | Database password | -            |
| `DB_NAME`     | Database name     | `jasaapp_db` |
| `DB_SSLMODE`  | SSL mode          | `disable`    |
| `JWT_SECRET`  | JWT secret key, at least 32 characters (required) | -            |

---

## License

[MIT License](LICENSE). Copyright (c) 2026 Rifki Aditya Hariyanto and Muhamad Dimas Nurzaky. Keep this copyright notice when you copy or reuse the code.
