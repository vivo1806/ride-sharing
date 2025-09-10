package domain

import (
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
	tripTypes "ride-sharing/services/trip-service/pkg/types"
	pbd "ride-sharing/shared/proto/driver"
	pb "ride-sharing/shared/proto/trip"
	"ride-sharing/shared/types"
)

type TripModal struct {
	ID       primitive.ObjectID
	UserID   string
	Status   string
	RideFare *RideFareModal
	Driver   *pb.TripDriver
}

//	func (t *TripModal) ToProto() *pb.Trip {
//		return &pb.Trip{
//			Id:           t.ID.Hex(),
//			UserID:       t.UserID,
//			SelectedFare: t.RideFare.ToProto(),
//			Status:       t.Status,
//			Driver:       t.Driver,
//			Route:        t.RideFare.Route.ToProto(), //:WARN: err
//		}
//	}
func (t *TripModal) ToProto() *pb.Trip {
	tripProto := &pb.Trip{
		Id:     t.ID.Hex(),
		UserID: t.UserID,
		Status: t.Status,
		Driver: t.Driver,
	}

	// Safely add SelectedFare
	if t.RideFare != nil {
		tripProto.SelectedFare = t.RideFare.ToProto()

		// Safely add Route inside RideFare
		if t.RideFare.Route != nil {
			tripProto.Route = t.RideFare.Route.ToProto()
		}
	}

	return tripProto
}

type TripRepository interface {
	CreateTrip(ctx context.Context, trip *TripModal) (*TripModal, error)
	SaveRideFare(ctx context.Context, f *RideFareModal) error
	GetRideFareByID(ctx context.Context, id string) (*RideFareModal, error)
	GetTripByID(ctx context.Context, id string) (*TripModal, error)
	UpdateTrip(ctx context.Context, tripID string, status string, driver *pbd.Driver) error
}

type TripService interface {
	CreateTrip(ctx context.Context, fare *RideFareModal) (*TripModal, error)
	GetRoute(ctx context.Context, pickup, destination *types.Coordinate) (*tripTypes.OsrmApiResponse, error)
	EstimatePackagesPriceWithRoute(route *tripTypes.OsrmApiResponse) []*RideFareModal
	GenerateTripFares(ctx context.Context, fares []*RideFareModal, userID string, route *tripTypes.OsrmApiResponse) ([]*RideFareModal, error)
	GetAndValidateFare(ctx context.Context, fareID, userID string) (*RideFareModal, error)
	GetTripByID(ctx context.Context, id string) (*TripModal, error)
	UpdateTrip(ctx context.Context, tripID string, status string, driver *pbd.Driver) error
}
