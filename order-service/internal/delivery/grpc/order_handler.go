package grpchandler

import (
	"context"
	"encoding/json"

	"order-service/internal/domain"
	"order-service/internal/usecase"
	pb "order-service/proto/order"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ══════════════════════════════════════════════
//  DELIVERY / gRPC LAYER
//  Реализует сгенерированный OrderServiceServer
// ══════════════════════════════════════════════

type OrderGRPCHandler struct {
	pb.UnimplementedOrderServiceServer
	uc *usecase.OrderUseCase
}

func NewOrderGRPCHandler(uc *usecase.OrderUseCase) *OrderGRPCHandler {
	return &OrderGRPCHandler{uc: uc}
}

// CreateOrder — gRPC endpoint 1
func (h *OrderGRPCHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	if req.UserId == "" || req.RouteId == "" || len(req.Items) == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id, route_id and items are required")
	}

	// Преобразуем proto → domain
	items := make([]domain.TicketItem, 0, len(req.Items))
	for _, item := range req.Items {
		var passenger domain.Passenger
		if err := json.Unmarshal([]byte(item.Passenger), &passenger); err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid passenger json: %v", err)
		}
		items = append(items, domain.TicketItem{
			SeatID:    item.SeatId,
			Passenger: passenger,
			Price:     item.Price,
		})
	}

	order, err := h.uc.CreateOrder(ctx, req.UserId, req.RouteId, items)
	if err != nil {
		if err == domain.ErrOrderMaxTickets {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "create order failed: %v", err)
	}

	return &pb.CreateOrderResponse{
		Success: true,
		OrderId: order.ID,
		Total:   order.TotalAmount,
	}, nil
}

// GetOrder — gRPC endpoint 2
func (h *OrderGRPCHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	if req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	order, err := h.uc.GetOrder(ctx, req.OrderId)
	if err != nil {
		if err == domain.ErrOrderNotFound {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &pb.GetOrderResponse{Order: domainToProto(order)}, nil
}

// GetUserOrders — gRPC endpoint 3
func (h *OrderGRPCHandler) GetUserOrders(ctx context.Context, req *pb.GetUserOrdersRequest) (*pb.GetUserOrdersResponse, error) {
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	orders, err := h.uc.GetUserOrders(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	pbOrders := make([]*pb.Order, 0, len(orders))
	for _, o := range orders {
		pbOrders = append(pbOrders, domainToProto(o))
	}
	return &pb.GetUserOrdersResponse{Orders: pbOrders}, nil
}

// CancelOrder — gRPC endpoint 4
func (h *OrderGRPCHandler) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.CancelOrderResponse, error) {
	if req.OrderId == "" || req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id and user_id are required")
	}

	err := h.uc.CancelOrder(ctx, req.OrderId, req.UserId)
	if err != nil {
		switch err {
		case domain.ErrOrderNotFound:
			return nil, status.Error(codes.NotFound, err.Error())
		case domain.ErrUnauthorized:
			return nil, status.Error(codes.PermissionDenied, err.Error())
		case domain.ErrOrderAlreadyPaid:
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &pb.CancelOrderResponse{Success: true, Message: "order cancelled"}, nil
}

// ── helpers ───────────────────────────────────

func domainToProto(o *domain.Order) *pb.Order {
	items := make([]*pb.TicketItem, 0, len(o.Items))
	for _, item := range o.Items {
		pJSON, _ := json.Marshal(item.Passenger)
		items = append(items, &pb.TicketItem{
			SeatId:    item.SeatID,
			Passenger: string(pJSON),
			Price:     item.Price,
		})
	}
	return &pb.Order{
		Id:          o.ID,
		UserId:      o.UserID,
		RouteId:     o.RouteID,
		Items:       items,
		TotalAmount: o.TotalAmount,
		Status:      string(o.Status),
		CreatedAt:   o.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
