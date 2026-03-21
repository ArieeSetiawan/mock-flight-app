package service

import (
	"flight-search/model"
	"sort"
)

type FlightScore struct {
	Flight model.Flights
	Score  float64
}

var (
	PricePercentageScoring    = 0.6
	DurationPercentageScoring = 0.3
	StopsPercentageScoring    = 0.1
)

// SortByBestValue sorts flights based on a composite "best value" score.
//
// The score is calculated using a weighted combination of:
//   - price (lower is better)
//   - duration (shorter is better)
//   - number of stops (fewer is better)
//
// Each component is normalized using min-max normalization across all flights,
// then combined using predefined weights:
//
//	totalScore = PricePercentageScoring * priceScore +
//	             DurationPercentageScoring * durationScore +
//	             StopsPercentageScoring * stopsScore
//
// Behavior:
//   - Flights are sorted in descending order of score (best value first).
//   - If two flights have the same score, the cheaper flight is prioritized.
//   - If all values in a category are equal (e.g., same price), that component defaults to 1.
//
// Parameters:
//
//	flights: slice of Flights to be scored and sorted
//
// Returns:
//
//	A new slice of Flights sorted by best value score.
//	Returns the original slice if it is empty.
func SortByBestValue(flights []model.Flights) []model.Flights {
	if len(flights) == 0 {
		return flights
	}

	minPrice, maxPrice := flights[0].Price.Amount, flights[0].Price.Amount
	minDuration, maxDuration := flights[0].Duration.TotalMinutes, flights[0].Duration.TotalMinutes
	maxStops := flights[0].Stops

	for _, f := range flights {
		if f.Price.Amount < minPrice {
			minPrice = f.Price.Amount
		}
		if f.Price.Amount > maxPrice {
			maxPrice = f.Price.Amount
		}
		if f.Duration.TotalMinutes < minDuration {
			minDuration = f.Duration.TotalMinutes
		}
		if f.Duration.TotalMinutes > maxDuration {
			maxDuration = f.Duration.TotalMinutes
		}
		if f.Stops > maxStops {
			maxStops = f.Stops
		}
	}

	scoredFlights := []FlightScore{}
	for _, f := range flights {
		var priceScore, durationScore, stopsScore float64

		if maxPrice != minPrice {
			priceScore = float64(maxPrice-f.Price.Amount) / float64(maxPrice-minPrice)
		} else {
			priceScore = 1
		}

		if maxDuration != minDuration {
			durationScore = float64(maxDuration-f.Duration.TotalMinutes) / float64(maxDuration-minDuration)
		} else {
			durationScore = 1
		}

		if maxStops != 0 {
			stopsScore = float64(maxStops-f.Stops) / float64(maxStops)
		} else {
			stopsScore = 1
		}

		totalScore := PricePercentageScoring*priceScore + DurationPercentageScoring*durationScore + StopsPercentageScoring*stopsScore
		scoredFlights = append(scoredFlights, FlightScore{Flight: f, Score: totalScore})
	}

	sort.SliceStable(scoredFlights, func(i, j int) bool {
		if scoredFlights[i].Score == scoredFlights[j].Score {
			return scoredFlights[i].Flight.Price.Amount < scoredFlights[j].Flight.Price.Amount
		}
		return scoredFlights[i].Score > scoredFlights[j].Score
	})

	result := []model.Flights{}
	for _, s := range scoredFlights {
		result = append(result, s.Flight)
	}

	return result
}
