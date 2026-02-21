# Makefile for ttui

BINARY_NAME=ttui
GO_BIN=/usr/local/go/bin/go

.PHONY: all build run clean tidy

all: build

build:
	@echo "🔨 Building ttui..."
	@export PATH=$$PATH:/usr/local/go/bin && $(GO_BIN) build -o $(BINARY_NAME) ./cmd/ttui/main.go
	@echo "✅ Build complete: ./$(BINARY_NAME)"

run: build
	@./$(BINARY_NAME)

tidy:
	@echo "🧹 Tidying go modules..."
	@export PATH=$$PATH:/usr/local/go/bin && $(GO_BIN) mod tidy

clean:
	@echo "🧼 Cleaning up..."
	@rm -f $(BINARY_NAME)
	@echo "Done."
