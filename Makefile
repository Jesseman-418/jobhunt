BINARY_NAME := jobhunt
MODULE := github.com/Jesseman-418/jobhunt
BUILD_DIR := bin

GOFLAGS := -trimpath
LDFLAGS := -s -w

.PHONY: build install test clean fmt lint vet

## build: Compile the binary to ./bin/
build:
	@mkdir -p $(BUILD_DIR)
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) .

## install: Install the binary to $GOPATH/bin
install:
	go install $(GOFLAGS) -ldflags "$(LDFLAGS)" .

## test: Run all tests
test:
	go test -v -race -count=1 ./...

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR)
	go clean

## fmt: Format all Go source files
fmt:
	gofmt -s -w .

## vet: Run go vet
vet:
	go vet ./...

## lint: Run fmt and vet together
lint: fmt vet

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
