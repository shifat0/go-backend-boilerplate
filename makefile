.PHONY: dev build run clean

# Run the server in dev mode with Air
dev:
	go tool air

# Build the Go binary
build:
	go build -o bin/app .

# Run the compiled binary
start:
	./bin/app

# Clean build artifacts
clean:
	rm -rf bin tmp
