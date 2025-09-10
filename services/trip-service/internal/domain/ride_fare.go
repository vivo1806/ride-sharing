package domain

import (
	"go.mongodb.org/mongo-driver/bson/primitive"

	tripTypes "ride-sharing/services/trip-service/pkg/types"
	pb "ride-sharing/shared/proto/trip"
)

type RideFareModal struct {
	ID              primitive.ObjectID
	UserID          string
	PackageSlug     string //:NOTE cab ,  luxury, creta
	TotalPriceInINR float64
	Route           *tripTypes.OsrmApiResponse
}

func (r *RideFareModal) ToProto() *pb.RideFare {
	return &pb.RideFare{
		Id:              r.ID.Hex(),
		UserID:          r.UserID,
		PackageSlug:     r.PackageSlug,
		TotalPriceInINR: r.TotalPriceInINR,
	}
}
func ToRideFaresProto(fare []*RideFareModal) []*pb.RideFare {
	var protoFare []*pb.RideFare
	for _, f := range fare {
		protoFare = append(protoFare, f.ToProto())
	}
	return protoFare
}
