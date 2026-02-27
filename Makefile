.PHONY: all build clean test proto deps tidy ent ui-deps ui-build host plugin

all: build

proto:
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
    	--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/iot/proto/*.proto

plugin: proto
	@echo "Building plugin..."
	@mkdir -p bin
	@go build -o bin/iot-plugin ./cmd/plugin
	@echo "Plugin built successfully: bin/iot-plugin"

host:
	@echo "Building host..."
	@mkdir -p bin
	@go build -o bin/iot-host ./cmd/host
	@echo "Host built successfully: bin/iot-host"

build: plugin host

clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf data/
	@echo "Cleaned successfully"

test:
	@echo "Running tests..."
	@go test -v ./...

run-plugin: plugin
	@echo "Running plugin..."
	@./bin/iot-plugin -data-dir ./data -db-path ./data/iot.db

run-host: host
	@echo "Running host..."
	@IOT_PLUGIN_PATH=./bin/iot-plugin ./bin/iot-host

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
