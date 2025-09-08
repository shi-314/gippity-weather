# AI Weather Image Server

Generates AI-powered weather visualization comics using OpenAI's image generation model and weather data pulled from the
Open Meteo API. Creates 3-panel comics showing morning, midday, and afternoon weather conditions with a person viewing
the sky from behind, appropriate clothing, and location-specific context. Comics are generated during application launch
and automatically updated at 04:00, 12:00, and 16:00 daily.

This project has been used in context of this
[blog post](https://blog.shvn.dev/posts/2025-seeed-studio-reterminal-e1002/).

![Weather Comics on ESP32 powered E Ink Display](https://blog.shvn.dev/posts/2025-seeed-studio-reterminal-e1002/cover_hu_56baf1ae1064ed0f.webp)

## Usage

```bash
go run main.go --openai-token YOUR_TOKEN --city "Berlin" --country-code "DE" --port 8080
```

## Requirements

- OpenAI API token for image generation
- The OpenAI organization needs to be verified in order to be able to use the `gpt-image-1` model.

## Endpoints

- `GET /weather` - Returns generated weather image (JPEG)
- `GET /health` - Health check
