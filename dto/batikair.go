package dto

type BatikAirFlight struct {
	FlightNumber    string   `json:"flightNumber"` // was FlightCode
	AirlineName     string   `json:"airlineName"`  // was Airline
	AirlineIATA     string   `json:"airlineIATA"`
	Origin          string   `json:"origin"`      // was FromAirport
	Destination     string   `json:"destination"` // was ToAirport
	DepartureTime   string   `json:"departureDateTime"`
	ArrivalTime     string   `json:"arrivalDateTime"`
	TravelTime      string   `json:"travelTime"` // "1h 45m"
	NumberOfStops   int      `json:"numberOfStops"`
	Fare            FareDto  `json:"fare"`
	SeatsAvailable  int      `json:"seatsAvailable"`
	AircraftModel   string   `json:"aircraftModel"`
	BaggageInfo     string   `json:"baggageInfo"`
	OnboardServices []string `json:"onboardServices"`
}

type FareDto struct {
	BasePrice    float64 `json:"basePrice"`
	Taxes        int     `json:"taxes"`
	TotalPrice   int     `json:"totalPrice"`
	CurrencyCode string  `json:"currencyCode"`
	Class        string  `json:"class"`
}

type BatikAirResponse struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Results []BatikAirFlight `json:"results"`
}
