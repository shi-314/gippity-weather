package imagegen

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"net/http"

	"gippity-weather/openmeteo"
	"github.com/sashabaranov/go-openai"
)

type ImageGenerator struct {
	client *openai.Client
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

const weatherPrompt = `Create a comic showing the weather conditions for today based on the following weather data. The image should capture the atmospheric conditions, sky appearance, and overall weather mood throughout the day. Use artistic interpretation to show how the weather would look and feel. Show a person from the far wearing appropriate cloths for the weather conditions. The comic is in landscape mode, it has three frames one showing the weather during the morning hours, one during the midday and one during the afternoon. Make sure the whole image has a white boarder around it.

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
