# PostgreSQL Migration Tool Makefile
# Author: Your Name
# Description: Cross-platform build system for pg-migrate CLI tool

# Application name and version
APP_NAME := pg-migrate
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME := $(shell date +%Y-%m-%d_%H:%M:%S)
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# Build flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT) -s -w"

# Directories
BUILD_DIR := build
DIST_DIR := dist
BINARY_DIR := bin

# Target platforms (OS/ARCH)
PLATFORMS := \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64 \
	freebsd/amd64

# Colors for output
RED := \033[31m
GREEN := \033[32m
YELLOW := \033[33m
BLUE := \033[34m
MAGENTA := \033[35m
CYAN := \033[36m
RESET := \033[0m

.PHONY: all build clean test deps help install uninstall dev release check-tools

# Default target
all: clean deps test build

# Help target
help: ## Show this help message
	@echo "$(CYAN)PostgreSQL Migration Tool - Build System$(RESET)"
	@echo "$(YELLOW)Available targets:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-15s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development build (current platform only)
dev: deps ## Build for development (current platform)
	@echo "$(BLUE)Building for development...$(RESET)"
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(APP_NAME) .
	@echo "$(GREEN)Development build complete: $(BINARY_DIR)/$(APP_NAME)$(RESET)"

# Build for all platforms
build: clean deps ## Build for all platforms
	@echo "$(BLUE)Building for all platforms...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@$(foreach platform,$(PLATFORMS), \
		echo "$(YELLOW)Building for $(platform)...$(RESET)"; \
		GOOS=$(word 1,$(subst /, ,$(platform))) \
		GOARCH=$(word 2,$(subst /, ,$(platform))) \
		$(GOBUILD) $(LDFLAGS) \
		-o $(BUILD_DIR)/$(APP_NAME)-$(word 1,$(subst /, ,$(platform)))-$(word 2,$(subst /, ,$(platform)))$(if $(findstring windows,$(platform)),.exe,) .; \
	)
	@echo "$(GREEN)Build complete! Binaries available in $(BUILD_DIR)/$(RESET)"

# Create release packages
release: build ## Create release packages (zip/tar.gz)
	@echo "$(BLUE)Creating release packages...$(RESET)"
	@mkdir -p $(DIST_DIR)
	@for file in $(BUILD_DIR)/*; do \
		if [ -f "$$file" ]; then \
			filename=$$(basename "$$file"); \
			platform=$$(echo "$$filename" | sed 's/$(APP_NAME)-//'); \
			if echo "$$platform" | grep -q "windows"; then \
				echo "$(YELLOW)Creating ZIP for $$platform...$(RESET)"; \
				cp "$$file" "$(APP_NAME).exe"; \
				cp README.md LICENSE* . 2>/dev/null || true; \
				zip -q "$(DIST_DIR)/$(APP_NAME)-$(VERSION)-$$platform.zip" "$(APP_NAME).exe" README.md LICENSE* 2>/dev/null || zip -q "$(DIST_DIR)/$(APP_NAME)-$(VERSION)-$$platform.zip" "$(APP_NAME).exe"; \
				rm -f "$(APP_NAME).exe"; \
			else \
				echo "$(YELLOW)Creating TAR.GZ for $$platform...$(RESET)"; \
				cp "$$file" "$(APP_NAME)"; \
				chmod +x "$(APP_NAME)"; \
				tar -czf "$(DIST_DIR)/$(APP_NAME)-$(VERSION)-$$platform.tar.gz" "$(APP_NAME)" README.md LICENSE* 2>/dev/null || tar -czf "$(DIST_DIR)/$(APP_NAME)-$(VERSION)-$$platform.tar.gz" "$(APP_NAME)"; \
				rm -f "$(APP_NAME)"; \
			fi; \
		fi; \
	done
	@echo "$(GREEN)Release packages created in $(DIST_DIR)/$(RESET)"
	@ls -la $(DIST_DIR)/

# Install locally (current platform)
install: dev ## Install binary to local system
	@echo "$(BLUE)Installing $(APP_NAME)...$(RESET)"
	@if [ "$(shell uname)" = "Darwin" ]; then \
		install_path="/usr/local/bin"; \
	else \
		install_path="$$HOME/.local/bin"; \
		mkdir -p "$$install_path"; \
	fi; \
	cp $(BINARY_DIR)/$(APP_NAME) "$$install_path/$(APP_NAME)"; \
	chmod +x "$$install_path/$(APP_NAME)"; \
	echo "$(GREEN)Installed $(APP_NAME) to $$install_path$(RESET)"

# Uninstall from local system
uninstall: ## Uninstall binary from local system
	@echo "$(YELLOW)Uninstalling $(APP_NAME)...$(RESET)"
	@if [ "$(shell uname)" = "Darwin" ]; then \
		install_path="/usr/local/bin"; \
	else \
		install_path="$$HOME/.local/bin"; \
	fi; \
	rm -f "$$install_path/$(APP_NAME)"; \
	echo "$(GREEN)Uninstalled $(APP_NAME) from $$install_path$(RESET)"

# Download dependencies
deps: ## Download and verify dependencies
	@echo "$(BLUE)Downloading dependencies...$(RESET)"
	$(GOMOD) download
	$(GOMOD) verify
	$(GOMOD) tidy
	@echo "$(GREEN)Dependencies updated$(RESET)"

# Run tests
test: ## Run tests
	@echo "$(BLUE)Running tests...$(RESET)"
	$(GOTEST) -v ./...
	@echo "$(GREEN)Tests completed$(RESET)"

# Run tests with coverage
test-coverage: ## Run tests with coverage report
	@echo "$(BLUE)Running tests with coverage...$(RESET)"
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(RESET)"

# Check for required tools
check-tools: ## Check if required tools are installed
	@echo "$(BLUE)Checking required tools...$(RESET)"
	@command -v go >/dev/null 2>&1 || { echo "$(RED)Go is not installed$(RESET)"; exit 1; }
	@command -v git >/dev/null 2>&1 || { echo "$(YELLOW)Git is not installed (version info will be limited)$(RESET)"; }
	@command -v pg_dump >/dev/null 2>&1 || { echo "$(YELLOW)pg_dump is not installed (required for runtime)$(RESET)"; }
	@command -v psql >/dev/null 2>&1 || { echo "$(YELLOW)psql is not installed (required for runtime)$(RESET)"; }
	@echo "$(GREEN)Tool check completed$(RESET)"

# Lint code
lint: ## Run golangci-lint
	@echo "$(BLUE)Running linter...$(RESET)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
		echo "$(GREEN)Linting completed$(RESET)"; \
	else \
		echo "$(YELLOW)golangci-lint not installed, skipping...$(RESET)"; \
		echo "$(CYAN)Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(RESET)"; \
	fi

# Format code
fmt: ## Format Go code
	@echo "$(BLUE)Formatting code...$(RESET)"
	$(GOCMD) fmt ./...
	@echo "$(GREEN)Code formatted$(RESET)"

# Clean build artifacts
clean: ## Clean build artifacts
	@echo "$(YELLOW)Cleaning build artifacts...$(RESET)"
	$(GOCLEAN)
	rm -rf $(BUILD_DIR) $(DIST_DIR) $(BINARY_DIR)
	rm -f coverage.out coverage.html
	@echo "$(GREEN)Clean completed$(RESET)"

# Quick build and run
run: dev ## Build and run with example parameters
	@echo "$(BLUE)Running $(APP_NAME) with --help...$(RESET)"
	./$(BINARY_DIR)/$(APP_NAME) --help

# Show build info
info: ## Show build information
	@echo "$(CYAN)Build Information:$(RESET)"
	@echo "  App Name:    $(APP_NAME)"
	@echo "  Version:     $(VERSION)"
	@echo "  Build Time:  $(BUILD_TIME)"
	@echo "  Git Commit:  $(GIT_COMMIT)"
	@echo "  Go Version:  $(shell go version)"
	@echo "  Platforms:   $(PLATFORMS)"

# Create GitHub release assets
github-release: release ## Prepare assets for GitHub release
	@echo "$(BLUE)Preparing GitHub release assets...$(RESET)"
	@echo "$(GREEN)Upload these files to your GitHub release:$(RESET)"
	@ls -la $(DIST_DIR)/
	@echo ""
	@echo "$(CYAN)Release notes template:$(RESET)"
	@echo "## What's New"
	@echo "- Feature 1"
	@echo "- Feature 2"
	@echo ""
	@echo "## Installation"
	@echo "Download the appropriate binary for your platform and add it to your PATH."
	@echo ""
	@echo "## Checksums"
	@cd $(DIST_DIR) && sha256sum * > checksums.txt && cat checksums.txt

# Docker build (bonus)
docker: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(RESET)"
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "$(GREEN)Docker image built: $(APP_NAME):$(VERSION)$(RESET)"

# Show available binaries
list: ## List built binaries
	@echo "$(CYAN)Built binaries:$(RESET)"
	@if [ -d "$(BUILD_DIR)" ]; then \
		ls -la $(BUILD_DIR)/; \
	else \
		echo "$(YELLOW)No binaries found. Run 'make build' first.$(RESET)"; \
	fi
	@echo ""
	@if [ -d "$(DIST_DIR)" ]; then \
		echo "$(CYAN)Release packages:$(RESET)"; \
		ls -la $(DIST_DIR)/; \
	fi
release-binaries: build ## Prepare raw binaries only for GitHub release
	@echo "$(BLUE)Copying raw binaries to $(DIST_DIR)...$(RESET)"
	@mkdir -p $(DIST_DIR)
	@for file in $(BUILD_DIR)/*; do \
		if [ -f "$$file" ]; then \
			cp "$$file" $(DIST_DIR)/; \
		fi; \
	done
	@echo "$(GREEN)Raw binaries copied to $(DIST_DIR)/$(RESET)"
	@ls -la $(DIST_DIR)/
