package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"gippity-weather/imagegen"
	"gippity-weather/openmeteo"
	"github.com/spf13/cobra"
)

var port string

var openaiToken string

func main() {
	// Check for required environment variables
	openaiToken = os.Getenv("OPENAI_TOKEN")
	if openaiToken == "" {
		log.Fatal("OPENAI_TOKEN environment variable is required")
	}

	var rootCmd = &cobra.Command{
		Use:   "gippity-weather",
		Short: "AI Weather Image Server",
		Long:  "A Go-based webserver that receives location and returns GPT generated images showing weather throughout the day",
		Run: func(cmd *cobra.Command, args []string) {
			startServer()
		},
	}

	rootCmd.Flags().StringVarP(&port, "port", "p", "8080", "Port to run the server on")

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func startServer() {
	http.HandleFunc("/weather", weatherHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Printf("Starting server on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	country := r.URL.Query().Get("country")

	if city == "" || country == "" {
		http.Error(w, "city and country parameters are required", http.StatusBadRequest)
		return
	}

	log.Printf("Weather request for city: %s, country: %s", city, country)

	client := openmeteo.NewClient()

	location, err := client.Geocoding(city, country)
	if err != nil {
		log.Printf("Geocoding error: %v", err)
		http.Error(w, "Failed to find location", http.StatusInternalServerError)
		return
	}

	weatherData, err := client.GetWeatherData(location.Latitude, location.Longitude)
	if err != nil {
		log.Printf("Weather data error: %v", err)
		http.Error(w, "Failed to fetch weather data", http.StatusInternalServerError)
		return
	}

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
		log.Printf("Image generation error: %v", err)
		http.Error(w, "Failed to initialize image generator", http.StatusInternalServerError)
		return
	}

	imageData, err := imageGen.GenerateWeatherImage(weatherData)
	if err != nil {
		log.Printf("Failed to generate image: %v", err)
		http.Error(w, "Failed to generate weather image", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(imageData)))
	w.WriteHeader(http.StatusOK)
	w.Write(imageData)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
