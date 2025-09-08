package imagegen

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gippity-weather/openmeteo"
	"github.com/sashabaranov/go-openai"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"slices"
	"time"
)

type ImageGenerator struct {
	client *openai.Client
}

type PeriodSummary struct {
	Period           string  `json:"period"`
	MinTemp          float64 `json:"min_temp"`
	MaxTemp          float64 `json:"max_temp"`
	MinWindSpeed     float64 `json:"min_wind_speed"`
	MaxWindSpeed     float64 `json:"max_wind_speed"`
	AvgCloudCover    float64 `json:"avg_cloud_cover"`
	MinPrecipitation float64 `json:"min_precipitation"`
	MaxPrecipitation float64 `json:"max_precipitation"`
	WeatherCodes     []int   `json:"weather_codes"`
}

type WeatherSummary []PeriodSummary

type PromptData struct {
	City    string         `json:"city"`
	Country string         `json:"country"`
	Weather WeatherSummary `json:"weather"`
}

func NewImageGenerator(token string) (*ImageGenerator, error) {
	if token == "" {
		return nil, fmt.Errorf("OpenAI token is required")
	}

	client := openai.NewClient(token)
	return &ImageGenerator{
		client: client,
	}, nil
}

func summarizeWeatherData(weather *openmeteo.WeatherResponse) (WeatherSummary, error) {
	if len(weather.Hourly.Time) == 0 {
		return nil, fmt.Errorf("no hourly weather data available")
	}

	morning := summarizePeriod(weather, 4, 11, "Morning")
	afternoon := summarizePeriod(weather, 12, 20, "Afternoon")

	return WeatherSummary{morning, afternoon}, nil
}

func summarizePeriod(weather *openmeteo.WeatherResponse, startHour, endHour int, periodName string) PeriodSummary {
	var temps, windSpeeds, windGusts, precips []float64
	var cloudCovers []int
	var weatherCodes []int

	for i, timeStr := range weather.Hourly.Time {
		t, err := time.Parse("2006-01-02T15:04", timeStr)
		if err != nil {
			continue
		}

		hour := t.Hour()
		if hour >= startHour && hour <= endHour {
			if i < len(weather.Hourly.Temperature2m) {
				temps = append(temps, weather.Hourly.Temperature2m[i])
			}
			if i < len(weather.Hourly.WindSpeed10m) {
				windSpeeds = append(windSpeeds, weather.Hourly.WindSpeed10m[i])
			}
			if i < len(weather.Hourly.WindGusts10m) {
				windGusts = append(windGusts, weather.Hourly.WindGusts10m[i])
			}
			if i < len(weather.Hourly.Precipitation) {
				precips = append(precips, weather.Hourly.Precipitation[i])
			}
			if i < len(weather.Hourly.CloudCover) {
				cloudCovers = append(cloudCovers, weather.Hourly.CloudCover[i])
			}
			if i < len(weather.Hourly.WeatherCode) {
				weatherCodes = append(weatherCodes, weather.Hourly.WeatherCode[i])
			}
		}
	}

	slices.Sort(weatherCodes)

	return PeriodSummary{
		Period:           periodName,
		MinTemp:          slices.Min(temps),
		MaxTemp:          slices.Max(temps),
		MinWindSpeed:     slices.Min(windSpeeds),
		MaxWindSpeed:     slices.Max(windGusts),
		AvgCloudCover:    average(cloudCovers),
		MinPrecipitation: slices.Min(precips),
		MaxPrecipitation: slices.Max(precips),
		WeatherCodes:     slices.Compact(weatherCodes),
	}
}

func average(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0
	for _, v := range values {
		sum += v
	}
	return math.Round((float64(sum)/float64(len(values)))*100) / 100
}

const weatherPrompt = `Create a comic showing the weather conditions for today based on the following data. The data includes the city location and summarized weather information for two time periods (morning, afternoon) with temperature ranges, wind speeds, cloud coverage, precipitation, and weather codes.

The comic should be in landscape mode with two frames showing:
1. Morning (4 AM - 11 AM) weather conditions
2. Afternoon (12 PM - 8 PM) weather conditions

For each frame, interpret the weather data to show:
- Temperature range in Celcius through clothing choices and environmental cues
- Wind speeds in m/s through movement of objects, clothing, and vegetation
- Cloud coverage through sky appearance and lighting
- Precipitation through rain, snow, or clear conditions
- Weather codes to determine overall weather patterns

Use the city and country information to provide appropriate geographic and cultural context for the visualization (architecture, landscape, vegetation, clothing styles appropriate for that region).

Show a person far away from the back looking at the sky in each frame wearing appropriate clothing and accessories for the weather conditions and location. Only include weather-appropriate accessories when the conditions call for them: umbrellas only when there is precipitation, sunglasses only for bright/sunny conditions with low cloud cover, hats only when needed for sun protection or cold temperatures, scarves only for cold weather, etc. Use artistic interpretation to capture the atmospheric conditions, sky appearance, and overall weather mood. Make sure the whole image has a white border around it and that each frame fits within the rendered image size.

Don't display any of the data directly as text except of the period.

Location and weather data: %s`

func (ig *ImageGenerator) GenerateWeatherImage(weather *openmeteo.WeatherResponse, city, country string) ([]byte, error) {
	weatherSummary, err := summarizeWeatherData(weather)
	if err != nil {
		return nil, fmt.Errorf("failed to summarize weather data: %w", err)
	}

	promptData := PromptData{
		City:    city,
		Country: country,
		Weather: weatherSummary,
	}

	promptJSON, err := json.Marshal(promptData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal prompt data: %w", err)
	}

	prompt := fmt.Sprintf(weatherPrompt, string(promptJSON))

	log.Printf("Generated prompt for image generation (length: %d chars):\n%s", len(prompt), prompt)

	resp, err := ig.client.CreateImage(context.Background(), openai.ImageRequest{
		Prompt: prompt,
		Model:  openai.CreateImageModelGptImage1,
		N:      1,
		Size:   openai.CreateImageSize1536x1024,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create image: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no image data returned from OpenAI")
	}

	// Log token usage information
	log.Printf("Token usage - Total: %d, Input: %d, Output: %d",
		resp.Usage.TotalTokens,
		resp.Usage.InputTokens,
		resp.Usage.OutputTokens)

	log.Printf("Input token details - Text: %d, Image: %d",
		resp.Usage.InputTokensDetails.TextTokens,
		resp.Usage.InputTokensDetails.ImageTokens)

	imageData := resp.Data[0]
	if imageData.B64JSON != "" {
		log.Printf("Decoding base64 image data")
		pngData, err := base64.StdEncoding.DecodeString(imageData.B64JSON)
		if err != nil {
			return nil, fmt.Errorf("failed to decode base64 image: %w", err)
		}

		log.Printf("Converting PNG to JPG")
		jpgData, err := convertPNGToJPG(pngData)
		if err != nil {
			return nil, fmt.Errorf("failed to convert PNG to JPG: %w", err)
		}

		return jpgData, nil
	} else {
		return nil, fmt.Errorf("no base64 image data found in response")
	}
}

func convertPNGToJPG(pngData []byte) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode PNG: %w", err)
	}

	var jpgBuffer bytes.Buffer

	options := &jpeg.Options{Quality: 85}
	err = jpeg.Encode(&jpgBuffer, img, options)
	if err != nil {
		return nil, fmt.Errorf("failed to encode as JPG: %w", err)
	}

	return jpgBuffer.Bytes(), nil
}
