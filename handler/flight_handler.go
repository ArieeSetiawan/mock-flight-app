package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"flight-search/apperror"
	"flight-search/model"
	"flight-search/service"
	"flight-search/utils"
)

type FlightHandler struct {
	service *service.FlightService
}

func NewFlightHandler(s *service.FlightService) *FlightHandler {
	return &FlightHandler{service: s}
}

func (h *FlightHandler) SearchFlights(c *fiber.Ctx) error {
	origin := strings.ToUpper(strings.TrimSpace(c.Query("origin")))
	destination := strings.ToUpper(strings.TrimSpace(c.Query("destination")))
	departureDateStr := strings.TrimSpace(c.Query("departure_date"))
	arrivalDateStr := strings.TrimSpace(c.Query("arrival_date"))
	minPriceStr := strings.TrimSpace(c.Query("min_price"))
	maxPriceStr := strings.TrimSpace(c.Query("max_price"))
	passengersStr := strings.TrimSpace(c.Query("passengers"))
	cabinClass := strings.TrimSpace(c.Query("cabin_class"))

	if origin == "" || destination == "" || departureDateStr == "" {
		return apperror.Send(c, 400, "invalid_origin_dest_date")
	}

	passengers := 1
	if passengersStr != "" {
		p, err := strconv.Atoi(passengersStr)
		if err != nil || p < 1 {
			return apperror.Send(c, 400, "invalid_passenger_input")
		}
		passengers = p
	}

	if cabinClass == "" {
		cabinClass = "economy"
	} else if !utils.IsValidCabinClass(cabinClass) {
		return apperror.Send(c, 400, "invalid_cabin_class")
	}

	departureDate, err := time.Parse("2006-01-02", departureDateStr)
	if err != nil {
		return apperror.Send(c, 400, "invalid_departure_date")
	}

	var arrivalDate time.Time
	if arrivalDateStr != "" {
		arrivalDate, err = time.Parse("2006-01-02", arrivalDateStr)
		if err != nil {
			return apperror.Send(c, 400, "invalid_arrival_date")
		}

		if arrivalDate.Before(departureDate) {
			return apperror.Send(c, 400, "arrival_must_be_after_departure")
		}
	}

	var minPrice, maxPrice float64

	if minPriceStr != "" {
		minPrice, err = strconv.ParseFloat(minPriceStr, 64)
		if err != nil {
			return apperror.Send(c, 400, "invalid_min_price")
		}
	}

	if maxPriceStr != "" {
		maxPrice, err = strconv.ParseFloat(maxPriceStr, 64)
		if err != nil {
			return apperror.Send(c, 400, "invalid_max_price")
		}
	}

	var stops *int
	if s := strings.TrimSpace(c.Query("stops")); s != "" {
		val, err := strconv.Atoi(s)
		if err != nil {
			return apperror.Send(c, 400, "invalid_stops")
		}
		stops = &val
	}

	airlines := []string{}
	if a := c.Query("airlines"); a != "" {
		for _, val := range strings.Split(a, ",") {
			val = strings.ToLower(strings.TrimSpace(val))

			if !utils.IsValidProvider(val) {
				return apperror.Send(c, 400, "invalid_airline")
			}

			airlines = append(airlines, val)
		}
	}

	searchRequest := model.SearchFlights{
		Origin:        origin,
		Destination:   destination,
		DepartureDate: departureDateStr,
		ArrivalDate:   arrivalDateStr,
		Passengers:    passengers,
		CabinClass:    cabinClass,

		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		Stops:      stops,
		Airlines:   airlines,
		MinDepTime: c.Query("min_dep_time"),
		MaxDepTime: c.Query("max_dep_time"),
		MinArrTime: c.Query("min_arr_time"),
		MaxArrTime: c.Query("max_arr_time"),
		MaxDuration: func() int {
			v, _ := strconv.Atoi(c.Query("max_duration"))
			return v
		}(),
		SortBy: c.Query("sort"),
		Order:  c.Query("order"),
	}

	flights, metadata, err := h.service.Search(c.Context(), searchRequest)
	if err != nil {
		return apperror.Send(c, 500, "internal_server_error")
	}

	filtered := h.service.FilterAndSortFlights(flights, searchRequest)

	coreSearch := model.CoreSearchRequest{
		Origin:        searchRequest.Origin,
		Destination:   searchRequest.Destination,
		DepartureDate: searchRequest.DepartureDate,
		ArrivalDate:   searchRequest.ArrivalDate,
		Passengers:    searchRequest.Passengers,
		CabinClass:    searchRequest.CabinClass,
	}

	resp := model.SearchFlightsResponse{
		SearchRequest: coreSearch,
		Metadata:      metadata,
		Flights:       filtered,
	}

	return c.JSON(resp)
}
