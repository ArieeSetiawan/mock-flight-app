package model

type SearchFlights struct {
	Origin        string
	Destination   string
	DepartureDate string
	ArrivalDate   string
	Passengers    int
	CabinClass    string

	MinPrice    float64
	MaxPrice    float64
	Stops       *int
	Airlines    []string
	MinDepTime  string
	MaxDepTime  string
	MinArrTime  string
	MaxArrTime  string
	MaxDuration int

	SortBy string
	Order  string
}

type FlightsMetadata struct {
	TotalResults       int   `json:"total_results"`
	ProvidersQueried   int   `json:"providers_queried"`
	ProvidersSucceeded int   `json:"providers_succeeded"`
	ProvidersFailed    int   `json:"providers_failed"`
	SearchTimeMs       int64 `json:"search_time_ms"`
	CacheHit           bool  `json:"cache_hit"`
}

type SearchFlightsResponse struct {
	SearchRequest SearchFlights   `json:"search_request"`
	Metadata      FlightsMetadata `json:"metadata"`
	Flights       []Flights       `json:"flights"`
}
