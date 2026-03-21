package provider

import (
	"context"
	"flight-search/model"
)

type Provider interface {
	SearchFlights(ctx context.Context, req model.SearchFlights) ([]model.Flights, error)
	Name() string
}
