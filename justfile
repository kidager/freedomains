# Free Domains

set dotenv-load

default:
    just --list

# Run command in dev container
run *args:
    docker compose run --rm dev {{args}}

# Run go command in dev container
go *args:
    docker compose run --rm dev go {{args}}

# Build the binary (in container)
build:
    just go build -o freedomains -ldflags="-s -w" .

# Build on host machine (requires local Go)
build-host:
    go build -o freedomains -ldflags="-s -w" .

# Install to $GOPATH/bin
install:
    just go install .

# Run the tests
test:
    just go test -v ./...

# Run the linter
lint:
    just run golangci-lint run

# Run security vulnerability check
vuln:
    just run govulncheck ./...

# Run all pre-commit checks
pre-commit:
    pre-commit run --all-files

# Install pre-commit hooks
pre-commit-install:
    pre-commit install
