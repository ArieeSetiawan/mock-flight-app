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

type BatikAirProvider struct {
	limiter *rate.Limiter
}

type BatikAirResponse struct {
	Code    int                  `json:"code"`
	Message string               `json:"message"`
	Results []dto.BatikAirFlight `json:"results"`
}

func NewBatikAirProvider() *BatikAirProvider {
	return &BatikAirProvider{
		limiter: rate.NewLimiter(10, 1),
	}
}

func (p *BatikAirProvider) SearchFlights(ctx context.Context, req model.SearchFlights) ([]model.Flights, error) {
	delay := time.Duration(200+rand.Intn(200)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	data, err := utils.LoadMockFlights("mocks/batik_air_search_response.json")
	if err != nil {
		return nil, err
	}

	var resp BatikAirResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	flights := mapper.NormalizeFlightData(resp.Results, utils.ProviderName.BATIKAIR)

	return flights, nil
}

func (p *BatikAirProvider) Name() string {
	return utils.ProviderName.BATIKAIR
}
