# JasaApp — Marketplace Jasa

Platform marketplace jasa berbasis web yang menghubungkan pengguna dengan penyedia jasa profesional. Dibangun dengan **Golang (Gin + GORM)** sebagai backend dan **React + Vite** sebagai frontend.

---

## Tech Stack

| Layer       | Teknologi                    |
| ----------- | ---------------------------- |
| Backend     | Go, Gin, GORM                |
| Database    | PostgreSQL                   |
| Auth        | JWT (golang-jwt/jwt/v5)      |
| Frontend    | React 18, Vite, Tailwind CSS |
| HTTP Client | Axios                        |
| Routing     | React Router DOM v6          |

---

## Fitur

- **Autentikasi** — Register & Login dengan JWT, role `user` / `provider`
- **Marketplace Jasa** — Buat, edit, hapus, dan cari jasa berdasarkan kategori
- **Booking** — Sistem pemesanan dengan pencegahan _double booking_ otomatis
- **Review** — Rating bintang 1-5 dan komentar (hanya untuk booking selesai)
- **Pembayaran** — Pencatatan transaksi dengan status `pending / success / failed`
- **Dashboard** — Halaman terpusat untuk booking, pembayaran, dan jasa

---

## Struktur Project

```
jasaapp/
├── main.go
├── .env.example
├── config/
│   ├── database.go        # Koneksi PostgreSQL + AutoMigrate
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
│   ├── response.go        # Standard JSON response
│   └── validator.go       # Input helpers
└── frontend/              # React + Vite SPA
    ├── src/
    │   ├── api/           # Axios API layer
    │   ├── components/    # Navbar, ServiceCard, BookingModal, dll
    │   ├── context/       # AuthContext (JWT state)
    │   ├── pages/         # Home, Login, Register, Dashboard, dll
    │   └── utils/         # helpers (format rupiah, tanggal, dll)
    └── vite.config.js
```

---

## Instalasi & Menjalankan

### Prasyarat

- Go 1.22+
- Node.js 18+
- PostgreSQL 15+

### 1. Clone repository

```bash
git clone https://github.com/username/jasaapp.git
cd jasaapp
```

### 2. Setup environment

```bash
cp .env.example .env
```

Edit `.env`:

```env
APP_ENV=development
PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=jasaapp_db
DB_SSLMODE=disable

JWT_SECRET=your_secret_key_min_32_chars
```

### 3. Buat database

```sql
CREATE DATABASE jasaapp_db;
```

### 4. Jalankan backend

```bash
go mod tidy
go run main.go
```

Server berjalan di `http://localhost:8080`. Tabel otomatis dibuat via AutoMigrate.

### 5. Jalankan frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173`

---

## API Reference

### Auth

| Method | Endpoint                | Auth | Body                          |
| ------ | ----------------------- | ---- | ----------------------------- |
| POST   | `/api/v1/auth/register` | -    | `name, email, password, role` |
| POST   | `/api/v1/auth/login`    | -    | `email, password`             |

### Services

| Method | Endpoint               | Auth | Keterangan                    |
| ------ | ---------------------- | ---- | ----------------------------- |
| GET    | `/api/v1/services`     | -    | List jasa, query `?category=` |
| GET    | `/api/v1/services/:id` | -    | Detail jasa                   |
| POST   | `/api/v1/services`     | JWT  | Buat jasa baru                |
| PUT    | `/api/v1/services/:id` | JWT  | Edit jasa (owner)             |
| DELETE | `/api/v1/services/:id` | JWT  | Hapus jasa (owner)            |

### Booking

| Method | Endpoint                     | Auth | Keterangan            |
| ------ | ---------------------------- | ---- | --------------------- |
| POST   | `/api/v1/booking`            | JWT  | Buat booking          |
| GET    | `/api/v1/booking`            | JWT  | List booking saya     |
| PUT    | `/api/v1/booking/:id/status` | JWT  | Update status booking |

### Review

| Method | Endpoint                       | Auth | Keterangan                              |
| ------ | ------------------------------ | ---- | --------------------------------------- |
| POST   | `/api/v1/reviews`              | JWT  | Buat review (harus ada booking selesai) |
| GET    | `/api/v1/services/:id/reviews` | -    | List review + rata-rata rating          |

### Payment

| Method | Endpoint           | Auth | Keterangan           |
| ------ | ------------------ | ---- | -------------------- |
| POST   | `/api/v1/payments` | JWT  | Buat pembayaran      |
| GET    | `/api/v1/payments` | JWT  | List pembayaran saya |

---

## Contoh Request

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

### Buat Jasa (dengan token)

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{
    "name": "Servis AC",
    "description": "Servis AC split dan window unit",
    "category": "teknologi",
    "price": 150000,
    "duration": 90
  }'
```

### Buat Booking

```bash
curl -X POST http://localhost:8080/api/v1/booking \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{
    "service_id": 1,
    "booking_date": "2026-03-20",
    "booking_time": "09:00",
    "duration": 90
  }'
```

---

## Halaman Frontend

| Halaman     | URL                  | Akses       |
| ----------- | -------------------- | ----------- |
| Beranda     | `/`                  | Public      |
| Login       | `/login`             | Public      |
| Register    | `/register`          | Public      |
| Detail Jasa | `/services/:id`      | Public      |
| Tambah Jasa | `/services/create`   | JWT         |
| Edit Jasa   | `/services/:id/edit` | JWT (owner) |
| Dashboard   | `/dashboard`         | JWT         |

---

## Database Schema

```
users          → id, name, email, password, role, created_at
services       → id, user_id, name, description, category, price, duration
bookings       → id, user_id, service_id, booking_date, booking_time, duration, status
reviews        → id, user_id, service_id, rating (1-5), comment
payments       → id, booking_id, amount, status, payment_method
```

---

## Arsitektur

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

| Variable      | Deskripsi         | Default      |
| ------------- | ----------------- | ------------ |
| `PORT`        | Port server       | `8080`       |
| `DB_HOST`     | Host database     | `localhost`  |
| `DB_PORT`     | Port database     | `5432`       |
| `DB_USER`     | Username database | `postgres`   |
| `DB_PASSWORD` | Password database | -            |
| `DB_NAME`     | Nama database     | `jasaapp_db` |
| `DB_SSLMODE`  | SSL mode          | `disable`    |
| `JWT_SECRET`  | Secret key JWT    | -            |

---

## License

MIT License — bebas digunakan dan dimodifikasi.
