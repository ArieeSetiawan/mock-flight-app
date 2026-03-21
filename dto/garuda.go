package dto

type GarudaResponse struct {
	Status  string         `json:"status"`
	Flights []GarudaFlight `json:"flights"`
}

type GarudaFlight struct {
	FlightID       string          `json:"flight_id"`
	Airline        string          `json:"airline"`
	AirlineCode    string          `json:"airline_code"`
	Departure      FlightPoint     `json:"departure"`
	Arrival        FlightPoint     `json:"arrival"`
	DurationMin    int             `json:"duration_minutes"`
	Stops          int             `json:"stops"`
	Aircraft       string          `json:"aircraft"`
	Price          FlightPrice     `json:"price"`
	AvailableSeats int             `json:"available_seats"`
	FareClass      string          `json:"fare_class"`
	Baggage        BaggageInfo     `json:"baggage"`
	Amenities      []string        `json:"amenities,omitempty"`
	Segments       []FlightSegment `json:"segments,omitempty"`
}

type FlightPoint struct {
	Airport  string `json:"airport"`
	City     string `json:"city,omitempty"`
	Time     string `json:"time"`
	Terminal string `json:"terminal,omitempty"`
}

type FlightPrice struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type BaggageInfo struct {
	CarryOn int `json:"carry_on"`
	Checked int `json:"checked"`
}

type FlightSegment struct {
	FlightNumber   string      `json:"flight_number"`
	Departure      FlightPoint `json:"departure"`
	Arrival        FlightPoint `json:"arrival"`
	DurationMin    int         `json:"duration_minutes"`
	LayoverMinutes int         `json:"layover_minutes,omitempty"`
}
