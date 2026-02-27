.PHONY: all build clean test proto deps tidy ent ui-deps ui-build

all: build

proto:
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
    	--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/iot/proto/*.proto

build: proto
	@echo "Building plugin..."
	@mkdir -p bin
	@go build -o bin/iot-plugin .
	@echo "Plugin built successfully: bin/iot-plugin"

clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf data/
	@echo "Cleaned successfully"

test:
	@echo "Running tests..."
	@go test -v ./...

run: build
	@echo "Running plugin..."
	@./bin/iot-plugin -data-dir ./data -db-path ./data/iot.db

deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

tidy:
	@echo "Tidying dependencies..."
	@go mod tidy

ent:
	@echo "Generating ent code..."
	@go generate ./ent

ui-deps:
	@echo "Installing UI dependencies..."
	@cd ui && pnpm install

ui-build:
	@echo "Building UI..."
	@cd ui && pnpm build
