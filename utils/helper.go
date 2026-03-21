package utils

import (
	"fmt"
	"os"
	"strings"
)

type FlightResponse interface{}

func LoadMockFlights(filePath string) ([]byte, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func parseTravelTime(s string) int {
	var hours, minutes int
	fmt.Sscanf(s, "%dh %dm", &hours, &minutes)
	return hours*60 + minutes
}

var AirportCityMap = map[string]string{
	"CGK": "Jakarta",
	"DPS": "Denpasar",
	"SUB": "Surabaya",
	"JKT": "Jakarta",
	"BDO": "Bandung",
	"MLG": "Malang",
}

func GetCityByAirport(code string) string {
	if city, ok := AirportCityMap[code]; ok {
		return city
	}
	return ""
}

var ProviderName = struct {
	AIRASIA  string
	LIONAIR  string
	GARUDA   string
	BATIKAIR string
}{
	AIRASIA:  "airasia",
	LIONAIR:  "lionair",
	GARUDA:   "garuda",
	BATIKAIR: "batikair",
}

var validProviders = map[string]struct{}{
	ProviderName.AIRASIA:  {},
	ProviderName.LIONAIR:  {},
	ProviderName.GARUDA:   {},
	ProviderName.BATIKAIR: {},
}

func IsValidProvider(name string) bool {
	_, ok := validProviders[strings.ToLower(name)]
	return ok
}

var cabin_class = struct {
	ECONOMY  string
	BUSINESS string
	FIRST    string
}{
	ECONOMY:  "economy",
	BUSINESS: "business",
	FIRST:    "first",
}

var validCabinClass = map[string]struct{}{
	"economy":  {},
	"business": {},
	"first":    {},
}

func IsValidCabinClass(name string) bool {
	_, ok := validCabinClass[strings.ToLower(name)]
	return ok
}
