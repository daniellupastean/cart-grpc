.PHONY: run build clean proto

BINARY_NAME=cart-grpc
BUILD_DIR=bin
PROTO_DIR=proto

run:
	go run main.go

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) main.go

clean:
	rm -rf $(BUILD_DIR)
	rm -f $(PROTO_DIR)/*.pb.go

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/cart.proto
