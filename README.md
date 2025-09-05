# AI Weather Image

- Go-based web server that generates a GPT weather image during startup and serves it via HTTP endpoint
- Location is configured via environment variables (COUNTRY_CODE and CITY)
- Weather image is generated once during startup using current day's weather data
- Image is served from memory with ETag support for efficient caching
- Uses a hard-coded prompt optimized for weather visualization

# Requirements

- Uses OpenMeteo API to fetch the weather for the location and the current day: weather code, wind speed & gusts,
  temperature and precipitation by hour.
- Use the following units: celcius, meter per second, millimeter

## Environment Variables

The application requires the following environment variables:

- `OPENAI_TOKEN`: Your OpenAI API token for image generation
- `COUNTRY_CODE`: Two-letter country code (e.g., "DE", "US", "GB")
- `CITY`: City name for weather data (e.g., "Berlin", "New York")

The application will fail to start if any of these variables are missing.

Example URL to get the API data:
https://api.open-meteo.com/v1/forecast?latitude=52.52&longitude=13.41&hourly=temperature_2m,precipitation,weather_code,wind_speed_10m,wind_gusts_10m,cloud_cover&timezone=auto&forecast_days=1

Returns:

```json
{
  "latitude": 52.52,
  "longitude": 13.419998,
  "generationtime_ms": 0.12278556823730469,
  "utc_offset_seconds": 7200,
  "timezone": "Europe/Berlin",
  "timezone_abbreviation": "GMT+2",
  "elevation": 38.0,
  "hourly_units": {
    "time": "iso8601",
    "temperature_2m": "°C",
    "precipitation": "mm",
    "weather_code": "wmo code",
    "wind_speed_10m": "km/h",
    "wind_gusts_10m": "km/h",
    "cloud_cover": "%"
  },
  "hourly": {
    "time": [
      "2025-09-05T00:00",
      "2025-09-05T01:00",
      "2025-09-05T02:00",
      "2025-09-05T03:00",
      "2025-09-05T04:00",
      "2025-09-05T05:00",
      "2025-09-05T06:00",
      "2025-09-05T07:00",
      "2025-09-05T08:00",
      "2025-09-05T09:00",
      "2025-09-05T10:00",
      "2025-09-05T11:00",
      "2025-09-05T12:00",
      "2025-09-05T13:00",
      "2025-09-05T14:00",
      "2025-09-05T15:00",
      "2025-09-05T16:00",
      "2025-09-05T17:00",
      "2025-09-05T18:00",
      "2025-09-05T19:00",
      "2025-09-05T20:00",
      "2025-09-05T21:00",
      "2025-09-05T22:00",
      "2025-09-05T23:00"
    ],
    "temperature_2m": [
      21.6, 21.3, 20.7, 20.4, 20.0, 18.3, 17.8, 17.9, 17.9, 17.6, 18.0, 18.7, 19.1, 18.8, 18.5, 19.2, 20.4, 20.9, 21.0,
      20.9, 19.8, 18.7, 17.9, 17.3
    ],
    "precipitation": [
      0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 1.8, 0.0, 0.0, 0.2, 0.9, 0.1, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0,
      0.0
    ],
    "weather_code": [2, 3, 3, 3, 3, 3, 3, 61, 3, 61, 61, 3, 61, 61, 61, 80, 3, 1, 2, 2, 3, 0, 2, 3],
    "wind_speed_10m": [
      4.9, 4.7, 7.3, 6.7, 11.6, 18.7, 11.1, 8.3, 5.1, 7.1, 8.7, 10.3, 11.3, 12.7, 15.9, 13.0, 13.1, 11.4, 10.6, 10.4,
      8.8, 5.4, 4.0, 5.6
    ],
    "wind_gusts_10m": [
      12.6, 9.4, 14.0, 16.9, 22.3, 32.4, 39.6, 22.7, 19.1, 14.8, 19.4, 22.3, 24.8, 27.7, 34.2, 31.0, 31.3, 29.5, 24.5,
      22.7, 26.3, 19.4, 14.0, 10.8
    ],
    "cloud_cover": [
      70, 100, 100, 100, 100, 100, 100, 100, 100, 99, 99, 100, 100, 100, 100, 96, 87, 43, 75, 38, 100, 0, 69, 100
    ]
  }
}
```

## Weather data

# Tasks

- [x] Add Cobra library for command line arguments
- [x] Implement a simple web server that start and let me set the port via command line argument
- [x] The webserver serves a simple endpoint /weather which accepts the following command line arguments:
  - city, country both string, the country is a country code
  - this endpoint just returns 200 for now without any payload
  - it logs the weather data for the current hour
- [x] Implement a module for the OpenMeteo API client
  - the client supports geocoding: to retrieve lat and lang based on country code and city: it just returns the first
    match
  - additionally it supports fetching weather data according to our requirements
  - I want to implement a data structure that represents the API response
- [x] Build the functionality to fetch the weather data according to the requirements
- [x] Add the OpenAI client library https://github.com/sashabaranov/go-openai
- [x] We pass in the OPENAI_TOKEN as an environment variable.
- [x] Implement a new module with the following interface: we pass in a `WeatherResponse` and it returns the generated
      image. The module has an internal hard-coded variable for the prompt describing that we want to have an image
      generated for the current days weather and it adds the weather data in some form to the prompt just add the
      serialized json payload to the prompt.
- [x] Clarify in which image format we receive the data from OpenAI
- [x] The generated image is then returned in our endpoint as a JPG
- [x] Implement startup-based image generation
  - Read COUNTRY_CODE and CITY environment variables on application startup
  - Perform geocoding and weather data fetching during startup
  - Generate weather image once during startup and keep it in memory
  - Store unix timestamp of image generation for ETag support
- [x] Add ETag header support for in-memory cached image
  - Return ETag header using unix timestamp of image generation
  - Handle If-None-Match header from clients
  - Return 304 Not Modified when ETag matches
- [x] Update /weather endpoint to serve pre-generated image
  - Remove city/country parameters from endpoint (now read from environment)
  - Return pre-generated image from memory with appropriate ETag headers
  - Endpoint should be fast since image is already generated
- [x] Add thread-safety to weather cache
  - Use sync.RWMutex for concurrent read/write access
  - Ensure cache is safe for multiple simultaneous HTTP requests
- [x] Implement background job for automatic weather updates
  - Schedule weather data refresh every 6 hours
  - Automatically regenerate weather image every 6 hours
  - Use Go's time.Ticker or similar mechanism for scheduling
  - Ensure background updates don't interfere with HTTP requests
  - Add graceful shutdown handling for background goroutines
