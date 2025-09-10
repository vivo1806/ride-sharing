package grpc

import (
	"context"
	"log"
	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/services/trip-service/internal/infrastructure/events"
	pb "ride-sharing/shared/proto/trip"
	"ride-sharing/shared/types"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type gRPCHandler struct {
	pb.UnimplementedTripServiceServer
	service   domain.TripService
	publisher *events.TripEventPublisher
}

func NewGRPChandler(server *grpc.Server, service domain.TripService,
	publisher *events.TripEventPublisher) *gRPCHandler {

	handler := &gRPCHandler{
		service:   service,
		publisher: publisher,
	}
	pb.RegisterTripServiceServer(server, handler)
	return handler
}

func (h *gRPCHandler) CreateTrip(ctx context.Context, req *pb.CreateTripRequest) (*pb.CreateTripResponse, error) {
	fareID := req.GetRideFareID()
	userID := req.GetUserID()
	RideFares, err := h.service.GetAndValidateFare(ctx, fareID, userID)
	if err != nil {

		return nil, status.Errorf(codes.Internal, "failed to validate fare: %v", err)
	}

	trip, err := h.service.CreateTrip(ctx, RideFares)

	if err != nil {

		return nil, status.Errorf(codes.Internal, "failed to CreateTrip: %v", err)
	}
	// :NOTE: sending event to rabbitMQ
	if err := h.publisher.PublishTripCreated(ctx, trip); err != nil {

		return nil, status.Errorf(codes.Internal, "failed to publish trip.event.created: %v", err)
	}

	return &pb.CreateTripResponse{
		TripID: trip.ID.Hex(),
	}, nil
}

func (h *gRPCHandler) PreviewTrip(ctx context.Context, req *pb.PreviewTripRequest) (*pb.PreviewTripResponse, error) {
	pickup := req.GetStartLocation()
	destination := req.GetEndLocation()

	pickCord := &types.Coordinate{
		Latitude:  destination.Latitude,
		Longitude: destination.Longitude,
	}

	destinationCord := &types.Coordinate{
		Latitude:  pickup.Latitude,
		Longitude: pickup.Longitude,
	}
	userID := req.GetUserID()
	route, err := h.service.GetRoute(ctx, pickCord, destinationCord)
	if err != nil {
		log.Println(err)
		return nil, status.Errorf(codes.Internal, "failed to get route: %v", err)
	}
	//estimation of tripFare with package

	estimatedPrice := h.service.EstimatePackagesPriceWithRoute(route)
	fares, err := h.service.GenerateTripFares(ctx, estimatedPrice, userID, route)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate trip fare: %v", err)
	}
	return &pb.PreviewTripResponse{
		Route:     route.ToProto(),
		RideFares: domain.ToRideFaresProto(fares),
	}, nil
}
