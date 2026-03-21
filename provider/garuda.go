package provider

import (
	"context"
	"encoding/json"
	"math/rand"
	"time"

	"flight-search/dto"
	"flight-search/mapper"
	"flight-search/model"
	"flight-search/utils"

	"golang.org/x/time/rate"
)

type GarudaProvider struct {
	limiter *rate.Limiter
}

type GarudaResponse struct {
	Status  string             `json:"status"`
	Flights []dto.GarudaFlight `json:"flights"`
}

func NewGarudaProvider() *GarudaProvider {
	return &GarudaProvider{
		limiter: rate.NewLimiter(10, 1),
	}
}

func (p *GarudaProvider) SearchFlights(ctx context.Context, req model.SearchFlights) ([]model.Flights, error) {
	delay := time.Duration(50+rand.Intn(50)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	data, err := utils.LoadMockFlights("mocks/garuda_indonesia_search_response.json")
	if err != nil {
		return nil, err
	}

	var resp GarudaResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	flights := mapper.NormalizeFlightData(resp.Flights, utils.ProviderName.GARUDA)

	return flights, nil
}

func (p *GarudaProvider) Name() string {
	return utils.ProviderName.GARUDA
}
