package main

import (
	"log"
	"net"

	"cart-grpc/internal"
	pb "cart-grpc/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Create the cart service
	cartService := internal.NewCartService()
	
	// Create the gRPC server
	grpcServer := internal.NewCartGRPCServer(cartService)

	// Create a TCP listener on port 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create a new gRPC server
	s := grpc.NewServer()

	// Register the cart service with the gRPC server
	pb.RegisterCartServiceServer(s, grpcServer)

	// Enable reflection for easier testing with tools like grpcurl
	reflection.Register(s)

	log.Println("Starting gRPC server on :50051...")
	
	// Start serving
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
