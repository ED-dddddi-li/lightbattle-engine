.PHONY: run build docker clean

# Run the server in development mode.
run:
	cd server && go run main.go

# Build the server binary.
build:
	cd server && go build -o ../bin/lightbattle main.go

# Build and run with Docker.
docker:
	docker-compose up --build

# Clean build artifacts.
clean:
	rm -rf bin/
	docker-compose down --rmi local 2>/dev/null || true
