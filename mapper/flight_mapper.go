package mapper

import (
	"flight-search/dto"
	"flight-search/model"
	"flight-search/utils"
	"fmt"
	"strings"
	"time"
)

type FlightResponse interface{}

// NormalizeFlightData converts provider-specific flight responses into a unified Flights model.
//
// This function handles normalization for multiple airline providers (e.g., AirAsia, BatikAir,
// LionAir, Garuda) and maps their respective DTO structures into a consistent internal format.
//
// Responsibilities:
//   - Parse and normalize date/time formats into RFC3339
//   - Calculate flight duration (in minutes and formatted string)
//   - Standardize baggage information into UnifiedBaggage
//   - Normalize cabin class, stops, and amenities
//   - Extract airline code from flight number
//   - Map provider-specific fields into the common Flights model
//
// Behavior:
//   - Each provider has custom parsing logic depending on its response format
//   - Invalid or unparsable data (e.g., time parsing errors) will be skipped
//   - If a provider is not recognized, an empty result is returned
//
// Parameters:
//
//	resp: raw provider response (must match expected DTO type for the given airline)
//	airline: provider identifier used to determine parsing logic
//
// Returns:
//
//	A slice of normalized Flights ready for aggregation and further processing.
func NormalizeFlightData(resp FlightResponse, airline string) []model.Flights {
	flights := []model.Flights{}

	switch airline {
	case utils.ProviderName.AIRASIA:
		data := resp.([]dto.AirAsiaFlight)
		for _, f := range data {
			depTime, _ := time.Parse(time.RFC3339, f.DepartTime)
			arrTime, _ := time.Parse(time.RFC3339, f.ArriveTime)
			durationMinutes := int(arrTime.Sub(depTime).Minutes())
			durationFormatted := fmt.Sprintf("%dh %dm", durationMinutes/60, durationMinutes%60)
			var stopsCount int
			if f.DirectFlight { // true if direct
				stopsCount = 0
			} else {
				stopsCount = len(f.Stops) // or 1 if only 1 stop info available
			}
			baggage := model.UnifiedBaggage{
				CarryOn: "",
				Checked: "",
			}
			if f.BaggageNote == "Cabin baggage only, checked bags additional fee" {
				baggage.CarryOn = "Cabin baggage only"
				baggage.Checked = "Additional fee"
			}

			fn := strings.TrimSpace(f.FlightCode)

			code := ""
			if len(fn) >= 2 {
				code = fn[:2]
			}

			flights = append(flights, model.Flights{
				ID:       fmt.Sprintf("%s_AirAsia", f.FlightCode),
				Provider: "AirAsia",
				Airline: model.Airline{
					Name: "AirAsia",
					Code: code,
				},
				FlightNumber: f.FlightCode,
				Departure: model.FlightSegment{
					Airport:   f.FromAirport,
					City:      utils.GetCityByAirport(f.FromAirport),
					Datetime:  depTime.Format(time.RFC3339),
					Timestamp: depTime.Unix(),
				},
				Arrival: model.FlightSegment{
					Airport:   f.ToAirport,
					City:      utils.GetCityByAirport(f.ToAirport),
					Datetime:  arrTime.Format(time.RFC3339),
					Timestamp: arrTime.Unix(),
				},
				Duration: model.FlightDuration{
					TotalMinutes: durationMinutes,
					Formatted:    durationFormatted,
				},
				Stops:          stopsCount,
				Price:          model.FlightPrice{Amount: f.PriceIDR, Currency: "IDR"},
				AvailableSeats: f.Seats,
				CabinClass:     f.CabinClass,
				Aircraft:       "",
				Amenities:      nil,
				Baggage:        baggage,
			})
		}
	case utils.ProviderName.BATIKAIR:
		data := resp.([]dto.BatikAirFlight)
		for _, f := range data {
			depTime, err := time.Parse("2006-01-02T15:04:05-0700", f.DepartureTime)
			if err != nil {
				fmt.Println("parse error:", err)
				continue
			}

			arrTime, err := time.Parse("2006-01-02T15:04:05-0700", f.ArrivalTime)
			if err != nil {
				fmt.Println("parse error:", err)
				continue
			}
			durationMinutes := int(arrTime.Sub(depTime).Minutes())
			durationFormatted := fmt.Sprintf("%dh %dm", durationMinutes/60, durationMinutes%60)
			baggage := model.UnifiedBaggage{
				CarryOn: "",
				Checked: "",
			}
			if f.BaggageInfo == "7kg cabin, 20kg checked" {
				baggage.CarryOn = "7 kg Cabin Baggage"
				baggage.Checked = "20 kg Checked Baggage"
			}

			var cabinClass string
			if f.Fare.Class == "Y" {
				cabinClass = "Economy"
			}

			fn := strings.TrimSpace(f.FlightNumber)

			code := ""
			if len(fn) >= 2 {
				code = fn[:2]
			}

			flights = append(flights, model.Flights{
				ID:       fmt.Sprintf("%s_BatikAir", f.FlightNumber),
				Provider: "BatikAir",
				Airline: model.Airline{
					Name: "BatikAir",
					Code: code,
				},
				FlightNumber: f.FlightNumber,
				Departure: model.FlightSegment{
					Airport:   f.Origin,
					City:      utils.GetCityByAirport(f.Origin),
					Datetime:  depTime.Format(time.RFC3339),
					Timestamp: depTime.Unix(),
				},
				Arrival: model.FlightSegment{
					Airport:   f.Destination,
					City:      utils.GetCityByAirport(f.Destination),
					Datetime:  arrTime.Format(time.RFC3339),
					Timestamp: arrTime.Unix(),
				},
				Duration: model.FlightDuration{
					TotalMinutes: durationMinutes,
					Formatted:    durationFormatted,
				},
				Stops:          f.NumberOfStops,
				Price:          model.FlightPrice{Amount: f.Fare.BasePrice, Currency: f.Fare.CurrencyCode},
				AvailableSeats: f.SeatsAvailable,
				CabinClass:     cabinClass,
				Aircraft:       f.AircraftModel,
				Amenities:      f.OnboardServices,
				Baggage:        baggage,
			})
		}
	case utils.ProviderName.LIONAIR:
		data := resp.([]dto.LionAirFlight)
		for _, f := range data {
			layout := "2006-01-02T15:04:05"
			depLoc := time.UTC
			arrLoc := time.UTC

			if f.Schedule.DepartureTimezone != "" {
				if loc, err := time.LoadLocation(f.Schedule.DepartureTimezone); err == nil {
					depLoc = loc
				}
			}

			if f.Schedule.ArrivalTimezone != "" {
				if loc, err := time.LoadLocation(f.Schedule.ArrivalTimezone); err == nil {
					arrLoc = loc
				}
			}

			depTime, _ := time.ParseInLocation(layout, f.Schedule.Departure, depLoc)
			arrTime, _ := time.ParseInLocation(layout, f.Schedule.Arrival, arrLoc)

			durationMinutes := int(arrTime.Sub(depTime).Minutes())
			durationFormatted := fmt.Sprintf("%dh %dm", durationMinutes/60, durationMinutes%60)
			baggage := model.UnifiedBaggage{
				CarryOn: "",
				Checked: "",
			}
			if f.Services.BaggageAllowance.Cabin == "7 kg" {
				baggage.CarryOn = "7 kg Cabin Baggage"
			}
			if f.Services.BaggageAllowance.Hold == "20 kg" {
				baggage.Checked = "20 kg Checked Baggage"
			}

			var cabinClass string
			if f.Pricing.FareType == "ECONOMY" {
				cabinClass = "Economy"
			}

			fn := strings.TrimSpace(f.ID)

			code := ""
			if len(fn) >= 2 {
				code = fn[:2]
			}

			var amenities []string
			if f.Services.WifiAvailable == true {
				amenities = append(amenities, "wifi")
			}
			if f.Services.MealsIncluded == true {
				amenities = append(amenities, "meal")
			}

			flights = append(flights, model.Flights{
				ID:       fmt.Sprintf("%s_LionAir", f.ID),
				Provider: "LionAir",
				Airline: model.Airline{
					Name: "LionAir",
					Code: code,
				},
				FlightNumber: f.ID,
				Departure: model.FlightSegment{
					Airport:   f.Route.From.Code,
					City:      f.Route.From.City,
					Datetime:  depTime.Format(time.RFC3339),
					Timestamp: depTime.Unix(),
				},
				Arrival: model.FlightSegment{
					Airport:   f.Route.To.Code,
					City:      f.Route.To.City,
					Datetime:  arrTime.Format(time.RFC3339),
					Timestamp: arrTime.Unix(),
				},
				Duration: model.FlightDuration{
					TotalMinutes: durationMinutes,
					Formatted:    durationFormatted,
				},
				Stops:          f.StopCount,
				Price:          model.FlightPrice{Amount: f.Pricing.Total, Currency: f.Pricing.Currency},
				AvailableSeats: f.SeatsLeft,
				CabinClass:     cabinClass,
				Aircraft:       f.PlaneType,
				Amenities:      amenities,
				Baggage:        baggage,
			})
		}
	case utils.ProviderName.GARUDA:
		data := resp.([]dto.GarudaFlight)
		layout := "2006-01-02T15:04:05Z07:00"

		for _, f := range data {
			depTime, err := time.Parse(layout, f.Departure.Time)
			if err != nil {
				fmt.Println("parse error:", err)
				continue
			}

			arrTime, err := time.Parse(layout, f.Arrival.Time)
			if err != nil {
				fmt.Println("parse error:", err)
				continue
			}
			durationMinutes := int(arrTime.Sub(depTime).Minutes())
			durationFormatted := fmt.Sprintf("%dh %dm", durationMinutes/60, durationMinutes%60)
			baggage := model.UnifiedBaggage{
				CarryOn: "",
				Checked: "",
			}
			if f.Baggage.CarryOn == 1 {
				baggage.CarryOn = "7 kg Cabin Baggage"
			}
			if f.Baggage.Checked == 2 {
				baggage.Checked = "30 kg Checked Baggage"
			}

			var cabinClass string
			if f.FareClass == "economy" {
				cabinClass = "Economy"
			}

			fn := strings.TrimSpace(f.FlightID)

			code := ""
			if len(fn) >= 2 {
				code = fn[:2]
			}

			stops := 0
			arrivalAirport := f.Arrival.Airport
			if len(f.Segments) > 1 {
				stops = len(f.Segments) - 1
				arrivalAirport = f.Segments[len(f.Segments)-1].Arrival.Airport
				lastArrTime, err := time.Parse(layout, f.Segments[len(f.Segments)-1].Arrival.Time)
				if err != nil {
					fmt.Println("parse error:", err)
					continue
				}
				durationMinutes = int(lastArrTime.Sub(depTime).Minutes())
				durationFormatted = fmt.Sprintf("%dh %dm", durationMinutes/60, durationMinutes%60)
			}

			flights = append(flights, model.Flights{
				ID:       fmt.Sprintf("%s_Garuda", f.FlightID),
				Provider: "Garuda",
				Airline: model.Airline{
					Name: "Garuda",
					Code: code,
				},
				FlightNumber: f.FlightID,
				Departure: model.FlightSegment{
					Airport:   f.Departure.Airport,
					City:      f.Departure.City,
					Datetime:  depTime.Format(time.RFC3339),
					Timestamp: depTime.Unix(),
				},
				Arrival: model.FlightSegment{
					Airport:   arrivalAirport,
					City:      utils.GetCityByAirport(arrivalAirport),
					Datetime:  arrTime.Format(time.RFC3339),
					Timestamp: arrTime.Unix(),
				},
				Duration: model.FlightDuration{
					TotalMinutes: durationMinutes,
					Formatted:    durationFormatted,
				},
				Stops:          stops,
				Price:          model.FlightPrice{Amount: f.Price.Amount, Currency: f.Price.Currency},
				AvailableSeats: f.AvailableSeats,
				CabinClass:     cabinClass,
				Aircraft:       f.Aircraft,
				Amenities:      f.Amenities,
				Baggage:        baggage,
			})
		}
	default:
	}

	return flights
}
