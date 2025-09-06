package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"gippity-weather/imagegen"
	"gippity-weather/openmeteo"
	"github.com/spf13/cobra"
)

var port string
var openaiToken string
var countryCode string
var city string

// Global cache for the generated weather image
type WeatherCache struct {
	mu        sync.RWMutex
	ImageData []byte
	Timestamp int64
	ETag      string
}

var weatherCache = &WeatherCache{}

func main() {

	var rootCmd = &cobra.Command{
		Use:   "gippity-weather",
		Short: "AI Weather Image Server",
		Long:  "A Go-based webserver that receives location and returns GPT generated images showing weather throughout the day",
		Run: func(cmd *cobra.Command, args []string) {
			// Validate required flags
			if openaiToken == "" {
				log.Fatal("--openai-token is required")
			}
			if countryCode == "" {
				log.Fatal("--country-code is required")
			}
			if city == "" {
				log.Fatal("--city is required")
			}
			// Create context for graceful shutdown
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			// Start server first for health checks
			log.Printf("Starting server on port %s...", port)

			// Generate weather image asynchronously after server starts
			go func() {
				log.Printf("Generating initial weather image for %s, %s...", city, countryCode)
				if err := generateWeatherImage(city, countryCode); err != nil {
					log.Printf("Failed to generate weather image: %v", err)
				} else {
					log.Println("Initial weather image generated successfully")
				}
			}()

			// Start background job scheduler
			go startBackgroundScheduler(ctx, city, countryCode)

			// Start HTTP server
			server := startServer()

			// Wait for interrupt signal to gracefully shutdown
			quit := make(chan os.Signal, 1)
			signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
			<-quit

			log.Println("Shutting down server...")
			cancel() // Cancel background jobs

			// Give server 30 seconds to shutdown gracefully
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer shutdownCancel()

			if err := server.Shutdown(shutdownCtx); err != nil {
				log.Printf("Server forced to shutdown: %v", err)
			}

			log.Println("Server exited")
		},
	}

	rootCmd.Flags().StringVarP(&port, "port", "p", "8080", "Port to run the server on")
	rootCmd.Flags().StringVarP(&openaiToken, "openai-token", "t", "", "OpenAI API token (required)")
	rootCmd.Flags().StringVarP(&countryCode, "country-code", "c", "", "Country code (required)")
	rootCmd.Flags().StringVarP(&city, "city", "", "", "City name (required)")

	rootCmd.MarkFlagRequired("openai-token")
	rootCmd.MarkFlagRequired("country-code")
	rootCmd.MarkFlagRequired("city")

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

	imageGen, err := imagegen.NewImageGenerator(openaiToken)
	if err != nil {
		return fmt.Errorf("image generator initialization failed: %w", err)
	}

	imageData, err := imageGen.GenerateWeatherImage(weatherData, city, countryCode)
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

func getNextScheduledTime() time.Time {
	scheduledHours := []int{4, 12, 16}
	now := time.Now()

	for _, hour := range scheduledHours {
		scheduledTime := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
		if scheduledTime.After(now) {
			return scheduledTime
		}
	}

	nextDay := now.AddDate(0, 0, 1)
	return time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), scheduledHours[0], 0, 0, 0, now.Location())
}

func startBackgroundScheduler(ctx context.Context, city, countryCode string) {
	log.Println("Background scheduler started - weather will be updated at 04:00, 12:00, and 16:00 daily")

	for {
		nextScheduledTime := getNextScheduledTime()
		duration := time.Until(nextScheduledTime)

		log.Printf("Next weather update scheduled for: %s (in %s)",
			nextScheduledTime.Format("15:04 on 2006-01-02"),
			duration.Truncate(time.Minute))

		timer := time.NewTimer(duration)

		select {
		case <-ctx.Done():
			timer.Stop()
			log.Println("Background scheduler stopping...")
			return
		case <-timer.C:
			log.Printf("Scheduled update: Regenerating weather image for %s, %s...", city, countryCode)
			if err := generateWeatherImage(city, countryCode); err != nil {
				log.Printf("Scheduled update failed: %v", err)
			} else {
				log.Println("Scheduled update: Weather image regenerated successfully")
			}
		}
	}
}

func startServer() *http.Server {
	http.HandleFunc("/weather", weatherHandler)
	http.HandleFunc("/health", healthHandler)

	server := &http.Server{
		Addr: ":" + port,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	return server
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
