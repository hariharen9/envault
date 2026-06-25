# envault Makefile
# Build targets for the envault CLI

BINARY_NAME=envault
VERSION?=0.1.0
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

.PHONY: build test lint install clean run fmt vet

## build: Build the envault binary
build:
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/envault

## install: Install envault to $GOPATH/bin
install:
	CGO_ENABLED=0 go install $(LDFLAGS) ./cmd/envault

## test: Run all tests
test:
	go test -v ./...

## test-race: Run tests with race detector
test-race:
	go test -race -v ./...

## lint: Run go vet
lint:
	go vet ./...

## fmt: Format all Go files
fmt:
	gofmt -s -w .

## vet: Run go vet
vet:
	go vet ./...

## clean: Remove build artifacts
clean:
	rm -rf bin/
	go clean

## run: Build and run
run: build
	./bin/$(BINARY_NAME)

## cross: Build for all platforms
cross:
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/envault
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd/envault
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/envault
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-arm64 ./cmd/envault
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd/envault

help: Makefile
	@echo "Usage: make [target]"
	@echo ""
	@sed -n 's/^##//p' $< | column -t -s ':' | sed -e 's/^/ /'
