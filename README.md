# Cart gRPC Service

Shopping cart management microservice using gRPC. Handles adding products to cart, updating quantities, and managing cart state before checkout.

## Project Structure

```
cart-grpc/
├── main.go
├── internal/
│   ├── cart.go         # Cart model and methods
│   ├── service.go      # Business logic
│   └── grpc_server.go  # gRPC handlers
├── proto/
│   ├── cart.proto      # Protocol buffer definitions
│   ├── cart.pb.go      # Generated protobuf code
│   └── cart_grpc.pb.go # Generated gRPC code
├── go.mod
└── go.sum
```

## gRPC Methods

- **GetCart** - Get customer's cart
- **AddItem** - Add product to cart
- **UpdateItem** - Update product quantity
- **RemoveItem** - Remove product from cart

## Usage

### Run

```bash
make run
```

Server starts on `localhost:50051`

## Examples

### Add product to cart

```bash
grpcurl -plaintext -d '{"cart_id": "user-001", "product_id": "prod-001", "quantity": 2}' localhost:50051 cart.CartService/AddItem
```

### Get customer cart

```bash
grpcurl -plaintext -d '{"cart_id": "user-001"}' localhost:50051 cart.CartService/GetCart
```

### Update product quantity

```bash
grpcurl -plaintext -d '{"cart_id": "user-001", "product_id": "prod-001", "quantity": 5}' localhost:50051 cart.CartService/UpdateItem
```

### Remove product from cart

```bash
grpcurl -plaintext -d '{"cart_id": "user-001", "product_id": "prod-001"}' localhost:50051 cart.CartService/RemoveItem
```
