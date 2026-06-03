.PHONY: check fmt vet lint test run build tidy

# Run before claiming a task done.
check: fmt vet lint test

fmt:
	gofmt -l -w .

vet:
	go vet ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed; skipping (install: https://golangci-lint.run)"

test:
	go test ./... -race -cover

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

tidy:
	go mod tidy
