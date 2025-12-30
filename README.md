# ⚡ FlashMart Pro - Backend API

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin_Framework-000000?style=for-the-badge&logo=go&logoColor=white)
![MySQL](https://img.shields.io/badge/MySQL-00000f?style=for-the-badge&logo=mysql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)

A production-grade E-commerce REST API built with **Golang**, following **Clean Architecture** principles. Designed for high concurrency with race-condition-proof inventory management.

## 🏗 Architecture
This project follows strict separation of concerns to ensure scalability and testability:

* **Handler Layer:** Manages HTTP requests/responses (Gin).
* **Service Layer:** Contains core business logic and validation.
* **Repository Layer:** Handles raw database queries (GORM).
* **Domain Layer:** Pure data structs and constants.

## ✨ Key Features
* **Atomic Transactions:** Uses Pessimistic Locking (`SELECT ... FOR UPDATE`) to prevent overselling inventory during high traffic.
* **RBAC (Role-Based Access Control):** distinct permissions for `Admin` vs `Customer`.
* **JWT Authentication:** Secure stateless authentication with type-safe middleware.
* **Industrial Pattern:** Dependency Injection used throughout `main.go`.

## 🛠 Tech Stack
* **Language:** Go (Golang)
* **Framework:** Gin Gonic
* **Database:** MySQL 8.0
* **ORM:** GORM
* **Auth:** JWT (JSON Web Tokens) + BCrypt
* **Config:** Godotenv

## 🚀 Getting Started

### 1. Prerequisites
* Go 1.21+
* MySQL Server

### 2. Configuration
Create a `.env` file in the root directory:
```env
DB_USER=root
DB_PASSWORD=yourpassword
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=flashmart
JWT_SECRET=production_secret_key
PORT=8080
```

### 3. Installation & Run

```bash
# Install dependencies
go mod tidy

# Run with hot-reload (if Air is installed)
air

# OR Run normally
go run cmd/api/main.go
```

*Note: The application will automatically migrate the database schema and seed a default Admin user on startup.*

## 🔌 API Endpoints

| Method | Endpoint | Role | Description |
| --- | --- | --- | --- |
| `POST` | `/register` | Public | Register a new customer |
| `POST` | `/login` | Public | Login and receive Bearer Token |
| `GET` | `/products` | Public | List all available products |
| `POST` | `/buy/:id` | Auth | Purchase a product (Decrements stock safely) |
| `POST` | `/products` | **Admin** | Create a new product |
| `DELETE` | `/products/:id` | **Admin** | Delete a product |

---

*Developed by [Shamodha Sahan](https://github.com/shamodhas)*
