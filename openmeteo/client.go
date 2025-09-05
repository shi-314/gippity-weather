package openmeteo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type Client struct {
	BaseURL      string
	GeocodingURL string
	HTTPClient   *http.Client
}

func NewClient() *Client {
	return &Client{
		BaseURL:      "https://api.open-meteo.com/v1",
		GeocodingURL: "https://geocoding-api.open-meteo.com/v1",
		HTTPClient:   &http.Client{},
	}
}

type GeocodingResponse struct {
	Results []Location `json:"results"`
}

type Location struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
}

type WeatherResponse struct {
	Latitude             float64     `json:"latitude"`
	Longitude            float64     `json:"longitude"`
	GenerationTimeMS     float64     `json:"generationtime_ms"`
	UTCOffsetSeconds     int         `json:"utc_offset_seconds"`
	Timezone             string      `json:"timezone"`
	TimezoneAbbreviation string      `json:"timezone_abbreviation"`
	Elevation            float64     `json:"elevation"`
	HourlyUnits          HourlyUnits `json:"hourly_units"`
	Hourly               HourlyData  `json:"hourly"`
}

type HourlyUnits struct {
	Time          string `json:"time"`
	Temperature2m string `json:"temperature_2m"`
	Precipitation string `json:"precipitation"`
	WeatherCode   string `json:"weather_code"`
	WindSpeed10m  string `json:"wind_speed_10m"`
	WindGusts10m  string `json:"wind_gusts_10m"`
	CloudCover    string `json:"cloud_cover"`
}

type HourlyData struct {
	Time          []string  `json:"time"`
	Temperature2m []float64 `json:"temperature_2m"`
	Precipitation []float64 `json:"precipitation"`
	WeatherCode   []int     `json:"weather_code"`
	WindSpeed10m  []float64 `json:"wind_speed_10m"`
	WindGusts10m  []float64 `json:"wind_gusts_10m"`
	CloudCover    []int     `json:"cloud_cover"`
}

func (c *Client) Geocoding(city, countryCode string) (*Location, error) {
	u := fmt.Sprintf("%s/search", c.GeocodingURL)
	params := url.Values{}
	params.Add("name", city)
	params.Add("country", countryCode)
	params.Add("count", "1")
	params.Add("language", "en")
	params.Add("format", "json")

	resp, err := c.HTTPClient.Get(u + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to make geocoding request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoding API returned status %d", resp.StatusCode)
	}

	var geocodingResp GeocodingResponse
	if err := json.NewDecoder(resp.Body).Decode(&geocodingResp); err != nil {
		return nil, fmt.Errorf("failed to decode geocoding response: %w", err)
	}

	if len(geocodingResp.Results) == 0 {
		return nil, fmt.Errorf("no location found for city %s in country %s", city, countryCode)
	}

	return &geocodingResp.Results[0], nil
}

func (c *Client) GetWeatherData(latitude, longitude float64) (*WeatherResponse, error) {
	u := fmt.Sprintf("%s/forecast", c.BaseURL)
	params := url.Values{}
	params.Add("latitude", strconv.FormatFloat(latitude, 'f', -1, 64))
	params.Add("longitude", strconv.FormatFloat(longitude, 'f', -1, 64))
	params.Add("hourly", "temperature_2m,precipitation,weather_code,wind_speed_10m,wind_gusts_10m,cloud_cover")
	params.Add("timezone", "auto")
	params.Add("forecast_days", "1")

	resp, err := c.HTTPClient.Get(u + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to make weather request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var weatherResp WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResp); err != nil {
		return nil, fmt.Errorf("failed to decode weather response: %w", err)
	}

	return &weatherResp, nil
}

