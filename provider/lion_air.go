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

type LionAirProvider struct {
	limiter *rate.Limiter
}

func NewLionAirProvider() *LionAirProvider {
	return &LionAirProvider{
		limiter: rate.NewLimiter(5, 1),
	}
}

type LionAirResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AvailableFlights []dto.LionAirFlight `json:"available_flights"`
	} `json:"data"`
}

func (p *LionAirProvider) SearchFlights(ctx context.Context, req model.SearchFlights) ([]model.Flights, error) {
	delay := time.Duration(100+rand.Intn(100)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	data, err := utils.LoadMockFlights("mocks/lion_air_search_response.json")
	if err != nil {
		return nil, err
	}

	var resp LionAirResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	flights := mapper.NormalizeFlightData(resp.Data.AvailableFlights, utils.ProviderName.LIONAIR)

	return flights, nil
}

func (p *LionAirProvider) Name() string {
	return utils.ProviderName.LIONAIR
}
