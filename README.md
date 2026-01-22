```md
# Go Backend Template

**Fiber + GORM + PostgreSQL + Viper**

A production-ready backend template built with **Golang**, designed for scalability, maintainability, and clean architecture.  
This template is suitable for REST APIs, SaaS backends, and microservices.

---

## ✨ Tech Stack

- **Golang**
- **Fiber** – Fast HTTP framework
- **GORM** – ORM for database access
- **PostgreSQL** – Relational database
- **Viper** – Configuration management
- **dotenv (.env)** – Environment variables

---

## 📁 Project Structure
```

.
├── cmd/
│ └── server/
│ └── main.go # Application entry point
│
├── internal/
│ ├── config/ # Application configuration (Viper)
│ ├── database/ # Database connection (GORM)
│ ├── handlers/ # HTTP handlers (controllers)
│ ├── middleware/ # Middlewares (auth, logging, etc.)
│ ├── model/ # GORM models / entities
│ ├── repository/ # Data access layer
│ ├── routes/ # Fiber routes
│ └── services/ # Business logic
│
├── pkg/
│ └── utils/ # Shared utility/helper functions
│
├── .env # Environment variables (local, ignored)
├── .env.example # Environment variable example
├── .gitignore
├── go.mod
├── go.sum
└── README.md

```

---

## 🧠 Architecture Overview

This template follows a **layered (clean) architecture**:

```

HTTP (Fiber)
↓
Handler
↓
Service (Business Logic)
↓
Repository (GORM)
↓
PostgreSQL

````

### Key Principles
- Separation of Concerns
- Dependency Injection
- Testability
- Production-ready structure

---

## ⚙️ Configuration (Viper)

Application configuration is managed using **Viper**, supporting:
- `.env` files
- OS environment variables
- Default values

### `.env.example`

```env
APP_PORT=3000

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=app_db
DB_SSLMODE=disable
DB_TIMEZONE=Asia/Jakarta
````

> ⚠️ Do NOT commit `.env` to version control.
> Always use `.env.example` as a reference.

---

## 🔌 Database (GORM + PostgreSQL)

Database connection is initialized once at application startup using GORM.

Example DSN format:

```
host=localhost user=postgres password=postgres dbname=app_db port=5432 sslmode=disable TimeZone=Asia/Jakarta
```

Connection pooling is configured for production use:

- Max open connections
- Max idle connections
- Connection lifetime

---

## 🚀 Running the Application

### 1️⃣ Copy environment file

```bash
cp .env.example .env
```

### 2️⃣ Install dependencies

```bash
go mod tidy
```

### 3️⃣ Run the server

```bash
go run ./cmd/server
```

The application will be available at:

```
http://localhost:8080
```

---

## 🧪 Testing

This template is **fully test-ready**:

- **Service layer** can be unit-tested without a database (mock repository)
- **Repository layer** can be tested with a test database
- **Handler layer** can be tested using Fiber's testing utilities

Run all tests:

```bash
go test ./...
```

---

## 🔐 Environment Strategy

- Local development: `.env`
- CI / Production: OS environment variables
- Configuration validation is performed at startup (fail-fast)

---

## 📌 Best Practices Applied

- `cmd/server` used as the executable entry point
- `internal` directory to restrict package visibility
- Centralized configuration management (Viper)
- No hardcoded credentials
- Ready for Docker, CI/CD, and cloud environments

---

## 📦 Suitable Use Cases

- REST API backend
- SaaS backend
- Assessment / job board systems
- Internal tools
- Microservices

---

## 📝 License

MIT License

---

## 🙌 Author

Built with ❤️ using Golang.

```

```
