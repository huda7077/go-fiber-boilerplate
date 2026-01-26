# Development Guide

## Getting Started

### 1. Setup Development Environment

```bash
# Clone repository
git clone <your-repo>
cd go-fiber-boilerplate

# Install dependencies
go mod download

# Setup environment
cp .env.example .env

# Start database
make docker-up
```

### 2. Project Structure Explained

#### `/cmd/app`
Application entrypoint. Contains `main.go` which initializes the application.

#### `/configs`
Application configuration including database connection and environment variables loading.

#### `/internal`
Private application code. Cannot be imported by external applications.

- **`/internal/delivery/http`**: HTTP layer (handlers, middleware, request/response DTOs)
- **`/internal/domain`**: Core business logic
  - **`/entity`**: Domain models/entities
  - **`/usecase`**: Business logic implementation (to be added)
- **`/internal/repository`**: Data access layer (to be added)

#### `/pkg`
Public packages that can be reused across projects.

- **`/exception`**: Custom error types and error handler
- **`/validation`**: Input validation helpers
- **`/logger`**: Logging utilities
- **`/utils`**: General utility functions

#### `/migrations`
Database migration files (when you add migration tool like Atlas or golang-migrate)

---

## Adding a New Feature (Example: User Management)

### Step 1: Define Entity

Create `internal/domain/entity/user.go` (already exists as example)

```go
package entity

import "time"

type User struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Name      string    `gorm:"size:255;not null" json:"name"`
    Email     string    `gorm:"size:255;uniqueIndex;not null" json:"email"`
    Password  string    `gorm:"size:255;not null" json:"-"`
    CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
```

### Step 2: Create Repository Interface & Implementation

Create `internal/repository/user_repository.go`

```go
package repository

import (
    "github.com/huda7077/go-fiber-boilerplate/internal/domain/entity"
    "gorm.io/gorm"
)

type UserRepository interface {
    Create(user *entity.User) error
    FindByID(id uint) (*entity.User, error)
    FindByEmail(email string) (*entity.User, error)
    Update(user *entity.User) error
    Delete(id uint) error
}

type userRepositoryImpl struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepositoryImpl{db: db}
}

func (r *userRepositoryImpl) Create(user *entity.User) error {
    return r.db.Create(user).Error
}

func (r *userRepositoryImpl) FindByID(id uint) (*entity.User, error) {
    var user entity.User
    err := r.db.First(&user, id).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

// ... implement other methods
```

### Step 3: Create Use Case

Create `internal/domain/usecase/user_usecase.go`

```go
package usecase

import (
    "github.com/huda7077/go-fiber-boilerplate/internal/domain/entity"
    "github.com/huda7077/go-fiber-boilerplate/internal/repository"
    "github.com/huda7077/go-fiber-boilerplate/pkg/exception"
)

type UserUseCase interface {
    GetUserByID(id uint) (*entity.User, error)
    CreateUser(user *entity.User) error
}

type userUseCaseImpl struct {
    userRepo repository.UserRepository
}

func NewUserUseCase(userRepo repository.UserRepository) UserUseCase {
    return &userUseCaseImpl{userRepo: userRepo}
}

func (u *userUseCaseImpl) GetUserByID(id uint) (*entity.User, error) {
    user, err := u.userRepo.FindByID(id)
    if err != nil {
        return nil, exception.NotFoundError{Message: "User not found"}
    }
    return user, nil
}

// ... implement other methods
```

### Step 4: Create Request & Response DTOs

Create `internal/delivery/http/request/user_request.go`

```go
package request

type CreateUserRequest struct {
    Name     string `json:"name" validate:"required,min=3"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
}

type UpdateUserRequest struct {
    Name  string `json:"name" validate:"omitempty,min=3"`
    Email string `json:"email" validate:"omitempty,email"`
}
```

Create `internal/delivery/http/response/user_response.go`

```go
package response

import "time"

type UserResponse struct {
    ID        uint      `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}
```

### Step 5: Create Handler

Create `internal/delivery/http/handler/user_handler.go`

```go
package handler

import (
    "strconv"

    "github.com/gofiber/fiber/v2"
    "github.com/huda7077/go-fiber-boilerplate/internal/delivery/http/request"
    "github.com/huda7077/go-fiber-boilerplate/internal/delivery/http/response"
    "github.com/huda7077/go-fiber-boilerplate/internal/domain/entity"
    "github.com/huda7077/go-fiber-boilerplate/internal/domain/usecase"
    "github.com/huda7077/go-fiber-boilerplate/pkg/validation"
)

type UserHandler struct {
    userUseCase usecase.UserUseCase
}

func NewUserHandler(userUseCase usecase.UserUseCase) *UserHandler {
    return &UserHandler{userUseCase: userUseCase}
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return err
    }

    user, err := h.userUseCase.GetUserByID(uint(id))
    if err != nil {
        return err
    }

    return c.JSON(response.UserResponse{
        ID:        user.ID,
        Name:      user.Name,
        Email:     user.Email,
        CreatedAt: user.CreatedAt,
    })
}

func (h *UserHandler) Create(c *fiber.Ctx) error {
    var req request.CreateUserRequest
    
    if err := c.BodyParser(&req); err != nil {
        return err
    }

    validation.Validate(&req)

    user := &entity.User{
        Name:     req.Name,
        Email:    req.Email,
        Password: req.Password, // Should hash password in real app
    }

    if err := h.userUseCase.CreateUser(user); err != nil {
        return err
    }

    return c.Status(fiber.StatusCreated).JSON(response.UserResponse{
        ID:        user.ID,
        Name:      user.Name,
        Email:     user.Email,
        CreatedAt: user.CreatedAt,
    })
}
```

### Step 6: Register Routes

Update `cmd/app/main.go` to wire up dependencies and register routes:

```go
// Initialize repository
userRepo := repository.NewUserRepository(db)

// Initialize use case
userUseCase := usecase.NewUserUseCase(userRepo)

// Initialize handler
userHandler := handler.NewUserHandler(userUseCase)

// Register routes
api := app.Group("/api/v1")
users := api.Group("/users")
users.Get("/:id", userHandler.GetByID)
users.Post("/", userHandler.Create)
```

---

## Error Handling

### Using Custom Errors

```go
// Not Found
return exception.NotFoundError{Message: "User not found"}

// Bad Request
return exception.BadRequestError{Message: "Invalid input"}

// Unauthorized
return exception.UnauthorizedError{Message: "Invalid credentials"}

// Conflict
return exception.ConflictError{Message: "Email already exists"}

// Validation (automatically handled by validation package)
validation.Validate(&request)
```

### Error Response Format

All errors follow this format:
```json
{
  "code": 404,
  "message": "Not Found",
  "data": "User not found"
}
```

---

## Validation

### Using Struct Tags

```go
type CreateUserRequest struct {
    Name     string `json:"name" validate:"required,min=3,max=100"`
    Email    string `json:"email" validate:"required,email"`
    Age      int    `json:"age" validate:"required,gte=18,lte=100"`
    Password string `json:"password" validate:"required,min=8"`
}
```

### Common Validation Tags

- `required` - Field must not be empty
- `email` - Must be valid email
- `min=N` - Minimum length/value
- `max=N` - Maximum length/value
- `gte=N` - Greater than or equal
- `lte=N` - Less than or equal
- `oneof=a b c` - Must be one of specified values
- `url` - Must be valid URL
- `uuid` - Must be valid UUID

See [validator documentation](https://github.com/go-playground/validator) for more tags.

---

## Database Migrations

### Using golang-migrate (recommended)

```bash
# Install
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Create migration
migrate create -ext sql -dir migrations -seq create_users_table

# Run migrations
migrate -path migrations -database "postgres://user:password@localhost:5432/dbname?sslmode=disable" up

# Rollback
migrate -path migrations -database "postgres://user:password@localhost:5432/dbname?sslmode=disable" down 1
```

### Migration File Example

`migrations/000001_create_users_table.up.sql`:
```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
```

`migrations/000001_create_users_table.down.sql`:
```sql
DROP TABLE IF EXISTS users;
```

---

## Testing

### Unit Test Example

Create `internal/domain/usecase/user_usecase_test.go`:

```go
package usecase_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    // ... your imports
)

// Mock repository
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) FindByID(id uint) (*entity.User, error) {
    args := m.Called(id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*entity.User), args.Error(1)
}

// Test
func TestGetUserByID_Success(t *testing.T) {
    mockRepo := new(MockUserRepository)
    useCase := usecase.NewUserUseCase(mockRepo)

    expectedUser := &entity.User{
        ID:    1,
        Name:  "John Doe",
        Email: "john@example.com",
    }

    mockRepo.On("FindByID", uint(1)).Return(expectedUser, nil)

    user, err := useCase.GetUserByID(1)

    assert.NoError(t, err)
    assert.Equal(t, expectedUser, user)
    mockRepo.AssertExpectations(t)
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -v ./internal/domain/usecase -run TestGetUserByID
```

---

## Common Commands

```bash
# Development
make watch          # Start with hot reload
make run           # Build and run
make build         # Build only

# Database
make docker-up     # Start database
make docker-down   # Stop database

# Cleanup
make clean         # Remove build artifacts
make tidy          # Clean up dependencies
```

---

## Best Practices

1. **Separation of Concerns**: Keep layers separated (delivery, domain, repository)
2. **Dependency Injection**: Pass dependencies through constructors
3. **Interface Usage**: Define interfaces in the layer that uses them
4. **Error Handling**: Use custom error types for different scenarios
5. **Validation**: Always validate input at the handler level
6. **Logging**: Use structured logging (slog)
7. **Testing**: Write tests for business logic (use cases)
8. **Documentation**: Keep README and code comments up to date

---

## Tips

- Use `make watch` for development with hot reload
- Always validate requests using the validation package
- Keep handlers thin - business logic belongs in use cases
- Use transactions for operations that modify multiple tables
- Log errors with context using slog
- Return appropriate HTTP status codes

---

## Troubleshooting

### Port Already in Use
```bash
# Find process using port 8080
lsof -i :8080

# Kill the process
kill -9 <PID>
```

### Database Connection Issues
- Check `.env` file configuration
- Ensure PostgreSQL is running (`make docker-up`)
- Verify credentials and database name
- Check firewall settings

### Module Import Issues
```bash
go mod tidy
go mod download
```
