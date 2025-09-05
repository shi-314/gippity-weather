package imagegen

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"gippity-weather/openmeteo"
	"github.com/sashabaranov/go-openai"
)

type ImageGenerator struct {
	client *openai.Client
}

func NewImageGenerator() (*ImageGenerator, error) {
	token := os.Getenv("OPENAI_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("OPENAI_TOKEN environment variable is required")
	}

	client := openai.NewClient(token)
	return &ImageGenerator{
		client: client,
	}, nil
}

const weatherPrompt = `Create a comic showing the weather conditions for today based on the following weather data. The image should capture the atmospheric conditions, sky appearance, and overall weather mood throughout the day. Use artistic interpretation to show how the weather would look and feel. Show a person from the far wearing appropriate cloths for the weather conditions. The comic is in landscape mode, it has three frames one showing the weather during the morning hours, one during the midday and one during the afternoon.

Weather data: %s`

func (ig *ImageGenerator) GenerateWeatherImage(weather *openmeteo.WeatherResponse) ([]byte, error) {
	weatherJSON, err := json.Marshal(weather)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal weather data: %w", err)
	}

	prompt := fmt.Sprintf(weatherPrompt, string(weatherJSON))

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

	// gpt-image-1 returns base64 data, not URLs
	imageData := resp.Data[0]
	if imageData.B64JSON != "" {
		log.Printf("Decoding base64 image data")
		return base64.StdEncoding.DecodeString(imageData.B64JSON)
	} else {
		return nil, fmt.Errorf("no base64 image data found in response")
	}
}

func (ig *ImageGenerator) downloadImage(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download image: status %d", resp.StatusCode)
	}

	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read image data: %w", err)
	}

	return imageData, nil
}
