# Go Fiber Boilerplate

A production-ready boilerplate for building REST APIs with Go and Fiber framework, following clean architecture principles.

## 🚀 Features

- ⚡ **Fiber Framework** - Fast, minimalist web framework
- 🏗️ **Clean Architecture** - Separation of concerns with clear layers
- 🗄️ **PostgreSQL** - Robust relational database
- 🔄 **GORM** - Feature-rich ORM
- 🔥 **Hot Reload** - Development with Air
- 🐳 **Docker Support** - Containerized development environment
- 📝 **Structured Logging** - Using Go's slog package
- ✅ **Input Validation** - Request validation with go-playground/validator
- 🛡️ **Error Handling** - Custom error types and centralized error handler
- ⚙️ **Environment Config** - Configuration management with Viper

## 📁 Project Structure

```
.
├── cmd/
│   └── app/                    # Application entrypoint
│       └── main.go
├── configs/                    # Configuration files
│   ├── config.go              # App configuration
│   └── database.go            # Database connection
├── internal/
│   ├── delivery/              # Presentation layer
│   │   └── http/
│   │       ├── handler/       # HTTP handlers
│   │       ├── middleware/    # HTTP middlewares
│   │       ├── request/       # Request DTOs
│   │       └── response/      # Response DTOs
│   ├── domain/                # Business logic layer
│   │   ├── entity/            # Domain entities/models
│   │   └── usecase/           # Business use cases (to be implemented)
│   └── repository/            # Data access layer (to be implemented)
├── pkg/                       # Reusable packages
│   ├── exception/             # Custom error types
│   ├── logger/                # Logging utilities
│   ├── utils/                 # General utilities
│   └── validation/            # Validation helpers
├── migrations/                # Database migrations
├── .air.toml                  # Air configuration for hot reload
├── .env.example               # Environment variables example
├── docker-compose.yaml        # Docker compose configuration
├── Dockerfile                 # Docker image definition
├── Makefile                   # Build and development commands
└── README.md
```

## 🛠️ Prerequisites

- Go 1.23 or higher
- Docker & Docker Compose (optional, for containerized database)
- PostgreSQL (if not using Docker)
- Air (for hot reload): `go install github.com/air-verse/air@latest`

## 📦 Installation

1. Clone the repository
```bash
git clone <your-repo-url>
cd go-fiber-boilerplate
```

2. Install dependencies
```bash
go mod download
```

3. Copy environment file
```bash
cp .env.example .env
```

4. Configure your `.env` file with your settings

5. Start PostgreSQL (using Docker)
```bash
make docker-up
```

## 🚀 Running the Application

### Development Mode (with hot reload)
```bash
make watch
```

### Build and Run
```bash
make run
```

### Build Only
```bash
make build
```

The server will start on `http://localhost:8080` (or the port specified in your `.env` file)

## 🐳 Docker Commands

```bash
# Start database container
make docker-up

# Stop database container
make docker-down
```

## 📝 Available Endpoints

- `GET /` - Welcome message
- `GET /health` - Health check endpoint

## 🏗️ Development Guide

### Adding a New Feature

1. **Define Entity** in `internal/domain/entity/`
2. **Create Repository Interface** in `internal/repository/`
3. **Implement Use Case** in `internal/domain/usecase/`
4. **Create Request/Response DTOs** in `internal/delivery/http/request` and `response/`
5. **Implement Handler** in `internal/delivery/http/handler/`
6. **Register Routes** in your route setup

### Error Handling

The boilerplate includes custom error types:
- `ValidationError` - For validation failures
- `NotFoundError` - For resource not found
- `UnauthorizedError` - For authentication failures
- `ConflictError` - For resource conflicts
- `BadRequestError` - For bad requests

Example usage:
```go
return exception.NotFoundError{Message: "User not found"}
```

### Adding Validation

Use struct tags for validation:
```go
type CreateUserRequest struct {
    Name  string `json:"name" validate:"required,min=3"`
    Email string `json:"email" validate:"required,email"`
}

// In handler
validation.Validate(&request)
```

## 🧪 Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## 📚 Tech Stack

- [Fiber](https://gofiber.io/) - Web framework
- [GORM](https://gorm.io/) - ORM
- [Viper](https://github.com/spf13/viper) - Configuration
- [Validator](https://github.com/go-playground/validator) - Validation
- [Air](https://github.com/air-verse/air) - Hot reload

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License.

## 👤 Author

Your Name

## 🙏 Acknowledgments

- Inspired by clean architecture principles
- Built with love using Go and Fiber
