package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"gippity-weather/imagegen"
	"gippity-weather/openmeteo"
	"github.com/spf13/cobra"
)

var port string
var openaiToken string

// Global cache for the generated weather image
type WeatherCache struct {
	mu        sync.RWMutex
	ImageData []byte
	Timestamp int64
	ETag      string
}

var weatherCache = &WeatherCache{}

func main() {
	openaiToken = os.Getenv("OPENAI_TOKEN")
	if openaiToken == "" {
		log.Fatal("OPENAI_TOKEN environment variable is required")
	}

	countryCode := os.Getenv("COUNTRY_CODE")
	if countryCode == "" {
		log.Fatal("COUNTRY_CODE environment variable is required")
	}

	city := os.Getenv("CITY")
	if city == "" {
		log.Fatal("CITY environment variable is required")
	}

	var rootCmd = &cobra.Command{
		Use:   "gippity-weather",
		Short: "AI Weather Image Server",
		Long:  "A Go-based webserver that receives location and returns GPT generated images showing weather throughout the day",
		Run: func(cmd *cobra.Command, args []string) {
			// Start server first for health checks
			log.Printf("Starting server on port %s...", port)

			// Generate weather image asynchronously after server starts
			go func() {
				log.Printf("Generating weather image for %s, %s...", city, countryCode)
				if err := generateWeatherImage(city, countryCode); err != nil {
					log.Printf("Failed to generate weather image: %v", err)
				} else {
					log.Println("Weather image generated successfully")
				}
			}()

			startServer()
		},
	}

	rootCmd.Flags().StringVarP(&port, "port", "p", "8080", "Port to run the server on")

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func generateWeatherImage(city, countryCode string) error {
	client := openmeteo.NewClient()

	location, err := client.Geocoding(city, countryCode)
	if err != nil {
		return fmt.Errorf("geocoding failed: %w", err)
	}

	log.Printf("Location found: %s, %s (%.4f, %.4f)", location.Name, location.Country, location.Latitude, location.Longitude)

	weatherData, err := client.GetWeatherData(location.Latitude, location.Longitude)
	if err != nil {
		return fmt.Errorf("weather data fetch failed: %w", err)
	}

	// Log current weather for debugging
	currentHour := time.Now().Hour()
	if currentHour < len(weatherData.Hourly.Time) {
		log.Printf("Current hour (%d) weather data:", currentHour)
		log.Printf("  Time: %s", weatherData.Hourly.Time[currentHour])
		log.Printf("  Temperature: %.1f°C", weatherData.Hourly.Temperature2m[currentHour])
		log.Printf("  Precipitation: %.1f mm", weatherData.Hourly.Precipitation[currentHour])
		log.Printf("  Weather Code: %d", weatherData.Hourly.WeatherCode[currentHour])
		log.Printf("  Wind Speed: %.1f m/s", weatherData.Hourly.WindSpeed10m[currentHour])
		log.Printf("  Wind Gusts: %.1f m/s", weatherData.Hourly.WindGusts10m[currentHour])
		log.Printf("  Cloud Cover: %d%%", weatherData.Hourly.CloudCover[currentHour])
	}

	imageGen, err := imagegen.NewImageGenerator(openaiToken)
	if err != nil {
		return fmt.Errorf("image generator initialization failed: %w", err)
	}

	imageData, err := imageGen.GenerateWeatherImage(weatherData)
	if err != nil {
		return fmt.Errorf("image generation failed: %w", err)
	}

	// Cache the image with timestamp (thread-safe)
	timestamp := time.Now().Unix()
	etag := strconv.FormatInt(timestamp, 10)

	weatherCache.mu.Lock()
	weatherCache.ImageData = imageData
	weatherCache.Timestamp = timestamp
	weatherCache.ETag = etag
	weatherCache.mu.Unlock()

	log.Printf("Weather image cached with ETag: %s", etag)
	return nil
}

func startServer() {
	http.HandleFunc("/weather", weatherHandler)
	http.HandleFunc("/health", healthHandler)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
	weatherCache.mu.RLock()

	imageData := weatherCache.ImageData
	etag := weatherCache.ETag
	weatherCache.mu.RUnlock()

	if len(imageData) == 0 {
		log.Println("Weather image not cached yet")
		http.Error(w, "Weather image not available", http.StatusInternalServerError)
		return
	}

	log.Printf("Serving weather image with ETag: %s", etag)

	if ifNoneMatch := r.Header.Get("If-None-Match"); ifNoneMatch == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(imageData)))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=3600")

	w.WriteHeader(http.StatusOK)
	w.Write(imageData)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
