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
		}
	}

	return PeriodSummary{
		Period:           periodName,
		MinTemp:          slices.Min(temps),
		MaxTemp:          slices.Max(temps),
		MinWindSpeed:     slices.Min(windSpeeds),
		MaxWindSpeed:     slices.Max(windGusts),
		AvgCloudCover:    average(cloudCovers),
		MinPrecipitation: slices.Min(precips),
		MaxPrecipitation: slices.Max(precips),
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

const promptGenerationInstruction = `You are a prompt engineer specializing in creating detailed image generation prompts. Based on the weather data provided, create a detailed and artistic prompt for image generation that will result in a compelling visual representation of the weather conditions.

The weather data includes:
- City and country location
- Morning and afternoon weather summaries with temperature, wind, clouds, and precipitation

Create a CONCISE prompt (maximum two paragraphs) that describes:
1. A landscape-oriented comic with two frames (morning and afternoon)
2. Specific visual elements that represent the weather conditions
3. Appropriate clothing and environmental details for the location
4. Artistic style and mood that captures the weather atmosphere
5. Cultural and geographic context appropriate for the location
6. Show only ONE person in each frame, viewed from behind, wearing weather-appropriate clothing
7. NO TEXT, LABELS, OR WORDS should appear anywhere in the image

Make the prompt concise, creative, and optimized for AI image generation. Focus on visual storytelling rather than just listing weather data.

Weather data to interpret: %s

Respond with ONLY the image generation prompt (maximum two paragraphs), no additional text or explanation.`

func (ig *ImageGenerator) generateImagePrompt(weather *openmeteo.WeatherResponse, city, country string) (string, error) {
	weatherSummary, err := summarizeWeatherData(weather)
	if err != nil {
		return "", fmt.Errorf("failed to summarize weather data: %w", err)
	}

	promptData := PromptData{
		City:    city,
		Country: country,
		Weather: weatherSummary,
	}

	promptJSON, err := json.Marshal(promptData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal prompt data: %w", err)
	}

	instruction := fmt.Sprintf(promptGenerationInstruction, string(promptJSON))

	resp, err := ig.client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model: openai.GPT4,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleUser,
				Content: instruction,
			},
		},
		MaxTokens:   1000,
		Temperature: 0.7,
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate prompt with ChatGPT: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no prompt generated by ChatGPT")
	}

	generatedPrompt := resp.Choices[0].Message.Content
	log.Printf("Generated prompt by ChatGPT (length: %d chars):\n%s", len(generatedPrompt), generatedPrompt)

	return generatedPrompt, nil
}

func (ig *ImageGenerator) GenerateWeatherImage(weather *openmeteo.WeatherResponse, city, country string) ([]byte, error) {
	// Step 1: Generate the image prompt using ChatGPT
	prompt, err := ig.generateImagePrompt(weather, city, country)
	if err != nil {
		return nil, fmt.Errorf("failed to generate image prompt: %w", err)
	}

	log.Printf("Using generated prompt for image generation (length: %d chars):\n%s", len(prompt), prompt)

	// Step 2: Generate the image using the generated prompt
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
