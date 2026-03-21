package service

import (
	"context"

	"flight-search/aggregator"
	"flight-search/model"
)

type FlightService struct {
	agg *aggregator.Aggregator
}

func NewFlightService(a *aggregator.Aggregator) *FlightService {
	return &FlightService{agg: a}
}

// Search retrieves flights based on the given search request.
// It delegates the search operation to the aggregator layer.
func (s *FlightService) Search(ctx context.Context, req model.SearchFlights) ([]model.Flights, model.FlightsMetadata, error) {
	flights, metadata, err := s.agg.Search(ctx, req)
	if err != nil {
		return nil, metadata, err
	}
	return flights, metadata, nil
}
