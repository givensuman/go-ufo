# Show available recipes
default:
    @just --list

# Run tests
test:
    go test -race -cover -coverpkg=./... ./...

# Run benchmarks
bench:
    go test -run='^$' -bench=. -benchmem ./...

# Format code
fmt:
    gofmt -w .

# Run go vet
vet:
    go vet ./...

# Run golangci-lint, which must be installed
lint:
    golangci-lint run
