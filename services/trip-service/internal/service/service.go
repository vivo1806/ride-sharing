package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"
	tripTypes "ride-sharing/services/trip-service/pkg/types"
	pbd "ride-sharing/shared/proto/driver"
	"ride-sharing/shared/proto/trip"
	"ride-sharing/shared/types"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type service struct {
	repo domain.TripRepository
}

func NewService(repo domain.TripRepository) *service { //:NOTE: constructor for new servie
	return &service{repo: repo}
}

func (s *service) CreateTrip(ctx context.Context, fair *domain.RideFareModal) (*domain.TripModal, error) {
	t := &domain.TripModal{
		ID:       primitive.NewObjectID(),
		UserID:   fair.UserID,
		Status:   "pending",
		RideFare: fair,
		Driver:   &trip.TripDriver{},
	}
	return s.repo.CreateTrip(ctx, t)
}

func (s *service) GetRoute(ctx context.Context, pickup, destination *types.Coordinate) (*tripTypes.OsrmApiResponse, error) {
	url := fmt.Sprintf("http://router.project-osrm.org/route/v1/driving/%f,%f;%f,%f?overview=full&geometries=geojson",
		pickup.Longitude, pickup.Latitude,
		destination.Longitude, destination.Latitude,
	)
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get response of OSRM API:%v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	log.Println("trip-service raw response:", string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to read response:%v", err)
	}
	var routeResp tripTypes.OsrmApiResponse
	if err := json.Unmarshal(body, &routeResp); err != nil {
		return nil, fmt.Errorf("failed to parse reponse:%v", err)
	}

	return &routeResp, nil
}

func (s *service) EstimatePackagesPriceWithRoute(route *tripTypes.OsrmApiResponse) []*domain.RideFareModal {
	basefare := GetBaseFare()
	estimateFares := make([]*domain.RideFareModal, len(basefare))
	for i, f := range basefare {
		estimateFares[i] = s.estimateFareRoute(f, route)
	}
	return estimateFares
}
func (s *service) GenerateTripFares(ctx context.Context, tripfares []*domain.RideFareModal, userID string, route *tripTypes.OsrmApiResponse) ([]*domain.RideFareModal, error) {
	fares := make([]*domain.RideFareModal, len(tripfares))
	for i, f := range tripfares {
		id := primitive.NewObjectID()
		fare := &domain.RideFareModal{
			UserID:          userID,
			ID:              id,
			TotalPriceInINR: f.TotalPriceInINR,
			PackageSlug:     f.PackageSlug,
		}
		if err := s.repo.SaveRideFare(ctx, fare); err != nil {
			return nil, fmt.Errorf("failed to save trip fare: %v", err)
		}
		fares[i] = fare
	}
	return fares, nil
}

func GetBaseFare() []*domain.RideFareModal {
	return []*domain.RideFareModal{
		{
			PackageSlug:     "suv",
			TotalPriceInINR: 150,
		},
		{
			PackageSlug:     "sedan",
			TotalPriceInINR: 200,
		},
		{
			PackageSlug:     "van",
			TotalPriceInINR: 250,
		},
		{
			PackageSlug:     "luxury",
			TotalPriceInINR: 300,
		},
	}
}

func (s *service) estimateFareRoute(f *domain.RideFareModal, route *tripTypes.OsrmApiResponse) *domain.RideFareModal {
	pricingCfg := tripTypes.DefaultPricingConfig()
	carPackagePrice := f.TotalPriceInINR
	distanceKm := route.Routes[0].Distance
	// durationInMinutes := route.Routes[0].Duration
	distanceFare := distanceKm * pricingCfg.PricePerUnitOfDist
	/* timeFare := durationInMinutes * pricingCfg.PricingPerMinute */
	totalPrice := distanceFare/50 + carPackagePrice
	return &domain.RideFareModal{
		TotalPriceInINR: totalPrice,
		PackageSlug:     f.PackageSlug,
	}
}

func (s *service) GetAndValidateFare(ctx context.Context, fareID, userID string) (*domain.RideFareModal, error) {
	fare, err := s.repo.GetRideFareByID(ctx, fareID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trip fare: %v", err)
	}
	if fare == nil {
		return nil, fmt.Errorf("This fare doesnt exists")
	}
	if userID != fare.UserID {
		return nil, fmt.Errorf("This error doesnt belong this user")
	}
	return fare, nil
}
func (s *service) GetTripByID(ctx context.Context, id string) (*domain.TripModal, error) {
	return s.repo.GetTripByID(ctx, id)
}

func (s *service) UpdateTrip(ctx context.Context, tripID string, status string, driver *pbd.Driver) error {
	return s.repo.UpdateTrip(ctx, tripID, status, driver)
}
