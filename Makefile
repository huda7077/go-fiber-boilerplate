APP_NAME=main
MAIN_FILE=./cmd/app/main.go

# Detect OS (Linux, Darwin=Mac, Windows_NT=Windows)
ifeq ($(OS),Windows_NT)
    EXE_EXT=.exe
    AIR_BIN=$(shell go env GOPATH)/bin/air.exe
else
    EXE_EXT=
    AIR_BIN=$(shell go env GOPATH)/bin/air
endif

BINARY=./tmp/$(APP_NAME)$(EXE_EXT)

.PHONY: all build run clean watch docker-up docker-down tidy

all: build

# Build the application
build:
	@echo "⚒️  Building..."
	@mkdir -p tmp
	@go build -o $(BINARY) $(MAIN_FILE)

# Run the application
run: build
	@echo "🚀 Running $(APP_NAME)..."
	@$(BINARY)

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -rf tmp

# Live Reload with Air
watch:
	@echo "👀 Starting Air for live reload..."
	@$(AIR_BIN)

# Tidy up dependencies
tidy:
	@echo "🧹 Tidying up Go modules..."
	@go mod tidy

# Docker compose up
docker-up:
	@echo "🐳 Starting Docker containers..."
	@if docker compose up -d --build 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose up -d --build; \
	fi

# Docker compose down
docker-down:
	@echo "🛑 Stopping Docker containers..."
	@if docker compose down 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose down; \
	fi
