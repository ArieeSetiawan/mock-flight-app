package service

import (
	"flight-search/model"
	"sort"
	"strings"
	"time"
)

func sameDate(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

func contains(arr []string, val string) bool {
	for _, v := range arr {
		if strings.EqualFold(v, val) {
			return true
		}
	}
	return false
}

func matchTimeRange(datetime, min, max string) bool {
	if min == "" && max == "" {
		return true
	}

	t, err := time.Parse(time.RFC3339, datetime)
	if err != nil {
		return false
	}

	current := t.Format("15:04")

	if min != "" && current < min {
		return false
	}
	if max != "" && current > max {
		return false
	}

	return true
}

// FilterAndSortFlights filters and sorts the given flights based on the search request.
//
// Parameters:
//
//	flights: slice of Flights to filter and sort
//	req: SearchFlights request containing criteria like DepartureDate
//
// Returns:
//
//	a new slice of Flights that match the criteria and sorted accordingly.
//	returns nil if DepartureDate is invalid.
func (s *FlightService) FilterAndSortFlights(
	flights []model.Flights,
	req model.SearchFlights,
) []model.Flights {

	targetDeparture, err := time.Parse("2006-01-02", req.DepartureDate)
	if err != nil {
		return nil
	}

	var targetArrival time.Time
	filterArrivalTime := false
	if req.ArrivalDate != "" {
		t, err := time.Parse("2006-01-02", req.ArrivalDate)
		if err == nil {
			targetArrival = t
			filterArrivalTime = true
		}
	}

	var result []model.Flights

	for _, f := range flights {
		departureTime, err := time.Parse(time.RFC3339, f.Departure.Datetime)
		if err != nil || !sameDate(departureTime, targetDeparture) {
			continue
		}

		if filterArrivalTime {
			arrivalTime, err := time.Parse(time.RFC3339, f.Arrival.Datetime)
			if err != nil || !sameDate(arrivalTime, targetArrival) {
				continue
			}
		}

		if f.Departure.Airport != req.Origin || f.Arrival.Airport != req.Destination {
			continue
		}

		if req.Passengers > f.AvailableSeats {
			continue
		}

		if !strings.EqualFold(f.CabinClass, req.CabinClass) {
			continue
		}

		if req.MinPrice > 0 && f.Price.Amount < req.MinPrice {
			continue
		}
		if req.MaxPrice > 0 && f.Price.Amount > req.MaxPrice {
			continue
		}

		if req.Stops != nil && f.Stops != *req.Stops {
			continue
		}

		if len(req.Airlines) > 0 && !containsAirline(req.Airlines, f.Provider) {
			continue
		}
		if !matchTimeRange(f.Arrival.Datetime, req.MinArrTime, req.MaxArrTime) {
			continue
		}

		if req.MaxDuration > 0 && f.Duration.TotalMinutes > req.MaxDuration {
			continue
		}

		result = append(result, f)
	}

	result = sortFlights(result, req.SortBy, req.Order)

	return result
}

// sortFlights sorts a slice of flights based on the given sortBy field and order.
//
// Parameters:
//
//	f: slice of Flights to be sorted
//	sortBy: field used for sorting. Supported values:
//	  - "score"            : sort by best value score (price, duration, stops)
//	  - "price"            : sort by price amount (default)
//	  - "duration"         : sort by total flight duration
//	  - "departure_time"   : sort by departure timestamp
//	  - "arrival_time"     : sort by arrival timestamp
//	order: sorting order, either "asc" or "desc" (case-insensitive).
//	  Any value other than "desc" will be treated as ascending order.
//
// Behavior:
//   - When sortBy is "score", flights are first sorted by best value (highest score first),
//     then reversed if order is ascending.
//   - For other sort types, sorting is performed directly using sort.Slice.
//
// Returns:
//
//	A sorted slice of Flights based on the specified criteria.
func sortFlights(f []model.Flights, sortBy, order string) []model.Flights {
	order = strings.ToLower(strings.TrimSpace(order))
	asc := order != "desc"

	if sortBy == "score" {
		sorted := SortByBestValue(f)
		if asc {
			for i, j := 0, len(sorted)-1; i < j; i, j = i+1, j-1 {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
		return sorted
	}

	sort.Slice(f, func(i, j int) bool {
		switch sortBy {
		case "duration":
			if asc {
				return f[i].Duration.TotalMinutes < f[j].Duration.TotalMinutes
			}
			return f[i].Duration.TotalMinutes > f[j].Duration.TotalMinutes

		case "departure_time":
			if asc {
				return f[i].Departure.Timestamp < f[j].Departure.Timestamp
			}
			return f[i].Departure.Timestamp > f[j].Departure.Timestamp

		case "arrival_time":
			if asc {
				return f[i].Arrival.Timestamp < f[j].Arrival.Timestamp
			}
			return f[i].Arrival.Timestamp > f[j].Arrival.Timestamp

		default: // price
			if asc {
				return f[i].Price.Amount < f[j].Price.Amount
			}
			return f[i].Price.Amount > f[j].Price.Amount
		}
	})

	return f
}

func containsAirline(req []string, airline string) bool {
	airlineLower := strings.ToLower(airline)

	for _, r := range req {
		if strings.ToLower(r) == airlineLower {
			return true
		}
	}
	return false
}
