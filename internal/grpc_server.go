package internal

import (
	"context"

	pb "cart-grpc/proto"
)

type CartGRPCServer struct {
	pb.UnimplementedCartServiceServer
	cartService *CartService
}

func NewCartGRPCServer(cartService *CartService) *CartGRPCServer {
	return &CartGRPCServer{
		cartService: cartService,
	}
}

func (s *CartGRPCServer) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.GetCartResponse, error) {
	cart, err := s.cartService.GetCart(req.CartId)
	if err != nil {
		if err == ErrCartNotFound {
			return &pb.GetCartResponse{
				Cart:  nil,
				Error: "cart not found",
			}, nil
		}
		return &pb.GetCartResponse{
			Cart:  nil,
			Error: "internal server error",
		}, nil
	}

	return &pb.GetCartResponse{
		Cart:  cart.ToProto(),
		Error: "",
	}, nil
}

func (s *CartGRPCServer) AddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.AddItemResponse, error) {
	cart, err := s.cartService.AddItemToCart(req.CartId, req.ProductId, int(req.Quantity))
	if err != nil {
		if err == ErrInvalidQuantity {
			return &pb.AddItemResponse{
				Cart:  nil,
				Error: "invalid quantity",
			}, nil
		}
		return &pb.AddItemResponse{
			Cart:  nil,
			Error: "internal server error",
		}, nil
	}

	return &pb.AddItemResponse{
		Cart:  cart.ToProto(),
		Error: "",
	}, nil
}

func (s *CartGRPCServer) UpdateItem(ctx context.Context, req *pb.UpdateItemRequest) (*pb.UpdateItemResponse, error) {
	cart, err := s.cartService.UpdateItemInCart(req.CartId, req.ProductId, int(req.Quantity))
	if err != nil {
		if err == ErrCartNotFound {
			return &pb.UpdateItemResponse{
				Cart:  nil,
				Error: "cart not found",
			}, nil
		}
		if err == ErrInvalidQuantity {
			return &pb.UpdateItemResponse{
				Cart:  nil,
				Error: "invalid quantity",
			}, nil
		}
		return &pb.UpdateItemResponse{
			Cart:  nil,
			Error: "internal server error",
		}, nil
	}

	return &pb.UpdateItemResponse{
		Cart:  cart.ToProto(),
		Error: "",
	}, nil
}

func (s *CartGRPCServer) RemoveItem(ctx context.Context, req *pb.RemoveItemRequest) (*pb.RemoveItemResponse, error) {
	cart, err := s.cartService.RemoveItemFromCart(req.CartId, req.ProductId)
	if err != nil {
		if err == ErrCartNotFound {
			return &pb.RemoveItemResponse{
				Cart:  nil,
				Error: "cart not found",
			}, nil
		}
		return &pb.RemoveItemResponse{
			Cart:  nil,
			Error: "internal server error",
		}, nil
	}

	return &pb.RemoveItemResponse{
		Cart:  cart.ToProto(),
		Error: "",
	}, nil
}
