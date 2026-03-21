package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"flight-search/dto"
	"flight-search/mapper"
	"flight-search/model"
	"flight-search/utils"

	"golang.org/x/time/rate"
)

type AirAsiaProvider struct {
	limiter *rate.Limiter
}

type AirAsiaResponse struct {
	Status  string              `json:"status"`
	Flights []dto.AirAsiaFlight `json:"flights"`
}

func NewAirAsiaProvider() *AirAsiaProvider {
	return &AirAsiaProvider{
		limiter: rate.NewLimiter(10, 1),
	}
}

func (p *AirAsiaProvider) SearchFlights(ctx context.Context, req model.SearchFlights) ([]model.Flights, error) {
	if err := p.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	delay := time.Duration(50+rand.Intn(100)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if rand.Float64() < 0.1 {
		return nil, fmt.Errorf("airasia provider failed")
	}

	data, err := utils.LoadMockFlights("mocks/airasia_search_response.json")
	if err != nil {
		return nil, err
	}

	var resp AirAsiaResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	flights := mapper.NormalizeFlightData(resp.Flights, utils.ProviderName.AIRASIA)

	return flights, nil
}

func (p *AirAsiaProvider) Name() string {
	return utils.ProviderName.AIRASIA
}
