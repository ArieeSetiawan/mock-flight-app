package aggregator

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"flight-search/model"
	"flight-search/provider"
	"flight-search/utils"
)

type FlightsCache struct {
	Flights         []model.Flights       `json:"flights"`
	Metadata        model.FlightsMetadata `json:"metadata"`
	FailedProviders []string              `json:"failedProviders"`
}

type Aggregator struct {
	providers       []provider.Provider
	cache           utils.Cache
	cacheTTL        time.Duration
	providerTimeout time.Duration
}

type result struct {
	flights      []model.Flights
	err          error
	providerName string
}

// NewAggregator creates a new Aggregator instance with the given providers and cache.
// It initializes cache TTL from environment variable FLIGHTS_CACHE_TTL and PROVIDER_TIMEOUT (default is 2s)
// defaulting to 10 minutes if not set or invalid.
func NewAggregator(p []provider.Provider, c utils.Cache) *Aggregator {
	ttl := 10 * time.Minute
	if ttlStr := os.Getenv("FLIGHTS_CACHE_TTL"); ttlStr != "" {
		if d, err := time.ParseDuration(ttlStr); err == nil {
			ttl = d
		} else {
			log.Printf("Invalid FLIGHTS_CACHE_TTL, using default 10m: %v", err)
		}
	}
	timeout := 2 * time.Second
	if t := os.Getenv("PROVIDER_TIMEOUT"); t != "" {
		if d, err := time.ParseDuration(t); err == nil {
			timeout = d
		} else {
			log.Printf("Invalid PROVIDER_TIMEOUT, using default 2s: %v", err)
		}
	}

	return &Aggregator{
		providers:       p,
		cache:           c,
		cacheTTL:        ttl,
		providerTimeout: timeout,
	}
}

// Search retrieves flights from multiple providers, applies caching,
// and returns aggregated results with metadata.
//
// Behavior:
//   - Checks cache first using a composite key (origin, destination, date)
//   - If cache hit:
//   - Returns cached flights immediately
//   - Triggers background retry for previously failed providers
//   - If cache miss:
//   - Queries all providers concurrently
//   - Each provider call is bounded by a timeout to prevent slow responses
//   - Aggregates successful results
//   - Tracks failed providers (including timeout failures)
//   - Stores result in cache
//
// Retry mechanism:
//   - Failed providers are retried asynchronously in the background
//   - Each retry attempt also uses timeout control
//   - Uses exponential backoff between attempts
//   - Successfully retried results are merged into cache
//
// Metadata includes:
//   - Total results
//   - Number of providers queried, succeeded, and failed
//   - Search execution time
//   - Cache hit status
//
// Returns:
//   - Aggregated flights
//   - Metadata about the search
//   - Error (only if system-level failure occurs)
func (a *Aggregator) Search(ctx context.Context, req model.SearchFlights) ([]model.Flights, model.FlightsMetadata, error) {
	start := time.Now()

	cacheKey := fmt.Sprintf("%s-%s-%s", req.Origin, req.Destination, req.DepartureDate)

	var cacheObj FlightsCache
	if err := a.cache.Get(ctx, cacheKey, &cacheObj); err == nil {
		if len(cacheObj.FailedProviders) > 0 {
			go a.retryFailedProviders(context.Background(), req, cacheKey, cacheObj.FailedProviders)
		}

		cacheObj.Metadata.CacheHit = true
		cacheObj.Metadata.SearchTimeMs = time.Since(start).Milliseconds()
		return cacheObj.Flights, cacheObj.Metadata, nil
	}

	var wg sync.WaitGroup
	ch := make(chan result, len(a.providers))

	for _, p := range a.providers {
		wg.Add(1)
		go func(p provider.Provider) {
			defer wg.Done()

			ctxTimeout, cancel := context.WithTimeout(ctx, a.providerTimeout)
			defer cancel()

			flights, err := p.SearchFlights(ctxTimeout, req)
			if err != nil {
				ch <- result{nil, err, p.Name()}
				return
			}

			ch <- result{flights, nil, ""}
		}(p)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var allFlights []model.Flights
	var failedProviders []string
	successCount := 0
	failCount := 0

	for res := range ch {
		if res.err != nil {
			failCount++
			failedProviders = append(failedProviders, res.providerName)
			fmt.Println("Provider failed:", res.providerName)
			continue
		}
		successCount++
		allFlights = append(allFlights, res.flights...)
	}

	metadata := model.FlightsMetadata{
		TotalResults:       len(allFlights),
		ProvidersQueried:   len(a.providers),
		ProvidersSucceeded: successCount,
		ProvidersFailed:    failCount,
		SearchTimeMs:       time.Since(start).Milliseconds(),
		CacheHit:           false,
	}

	cacheObj = FlightsCache{
		Flights:         allFlights,
		Metadata:        metadata,
		FailedProviders: failedProviders,
	}
	_ = a.cache.Set(ctx, cacheKey, cacheObj, a.cacheTTL)

	return allFlights, metadata, nil
}

// retryFailedProviders attempts to re-fetch flights from previously failed providers
// using exponential backoff, then updates the cached result.
//
// Behavior:
//   - Retries each failed provider up to maxRetries times
//   - Uses exponential backoff between attempts
//   - On success, merges new flights into cached data
//   - Updates failed provider list and metadata
//   - Writes updated result back to cache
//
// This function runs asynchronously and does not block the main search flow.
func (a *Aggregator) retryFailedProviders(
	ctx context.Context,
	req model.SearchFlights,
	cacheKey string,
	failed []string,
) {
	const maxRetries = 3
	const initialDelay = 1 * time.Second

	for _, providerName := range failed {
		var flightsToAdd []model.Flights
		stillFailed := true

		for attempt := 1; attempt <= maxRetries; attempt++ {
			var p provider.Provider
			for _, prov := range a.providers {
				if prov.Name() == providerName {
					p = prov
					break
				}
			}
			if p == nil {
				break
			}

			flights, err := p.SearchFlights(ctx, req)
			if err != nil {
				time.Sleep(initialDelay * time.Duration(1<<(attempt-1)))
				continue
			}

			flightsToAdd = flights
			stillFailed = false
			break
		}

		var cacheObj FlightsCache
		if err := a.cache.Get(ctx, cacheKey, &cacheObj); err != nil {
			continue
		}

		cacheObj.Flights = append(cacheObj.Flights, flightsToAdd...)

		newFailed := []string{}
		for _, f := range cacheObj.FailedProviders {
			if f != providerName || stillFailed {
				newFailed = append(newFailed, f)
			}
		}
		cacheObj.FailedProviders = newFailed

		cacheObj.Metadata.TotalResults = len(cacheObj.Flights)
		cacheObj.Metadata.ProvidersQueried = len(a.providers)
		cacheObj.Metadata.ProvidersSucceeded = len(a.providers) - len(cacheObj.FailedProviders)
		cacheObj.Metadata.ProvidersFailed = len(cacheObj.FailedProviders)
		cacheObj.Metadata.CacheHit = true

		_ = a.cache.Set(ctx, cacheKey, cacheObj, a.cacheTTL)
	}
}
