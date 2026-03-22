package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Location struct {
	City    string
	Region  string
	Country string
	Lat     float64
	Lon     float64
}

type CurrentWeather struct {
	Temperature   float64
	FeelsLike     float64
	Humidity      int
	WindSpeed     float64
	WindDirection int
	WeatherCode   int
	IsDay         bool
	Precipitation float64
	CloudCover    int
	Pressure      float64
	Visibility    float64
	UVIndex       float64
}

type HourlyForecast struct {
	Time          string
	Temperature   float64
	FeelsLike     float64
	Humidity      int
	Precipitation float64
	WeatherCode   int
	WindSpeed     float64
	WindDirection int
	CloudCover    int
	Visibility    float64
	UVIndex       float64
}

type DailyForecast struct {
	Date            string
	WeatherCode     int
	TempMax         float64
	TempMin         float64
	Sunrise         string
	Sunset          string
	PrecipitationSum float64
	PrecipProb      int
	WindSpeedMax    float64
	WindDirection   int
	UVIndexMax      float64
}

type HistoricalPrecip struct {
	Date          string
	Precipitation float64
}

type WeatherData struct {
	Location        Location
	Current         CurrentWeather
	Hourly          []HourlyForecast
	Daily           []DailyForecast
	HistoricalPrecip []HistoricalPrecip
}

type geocodeResponse struct {
	Results []struct {
		Name    string  `json:"name"`
		Admin1  string  `json:"admin1"`
		Country string  `json:"country"`
		Lat     float64 `json:"latitude"`
		Lon     float64 `json:"longitude"`
	} `json:"results"`
}

func SearchLocations(query string) ([]Location, error) {
	url := fmt.Sprintf(
		"https://geocoding-api.open-meteo.com/v1/search?name=%s&count=5&language=en&format=json",
		query,
	)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("geocode request failed: %w", err)
	}
	defer resp.Body.Close()

	var raw geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode geocode response: %w", err)
	}

	var results []Location
	for _, r := range raw.Results {
		results = append(results, Location{
			City:    r.Name,
			Region:  r.Admin1,
			Country: r.Country,
			Lat:     r.Lat,
			Lon:     r.Lon,
		})
	}
	return results, nil
}

type geoResponse struct {
	City       string  `json:"city"`
	RegionName string  `json:"regionName"`
	Country    string  `json:"country"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	Status     string  `json:"status"`
}

type openMeteoResponse struct {
	Current struct {
		Temperature2m    float64 `json:"temperature_2m"`
		ApparentTemp     float64 `json:"apparent_temperature"`
		RelativeHumidity int     `json:"relative_humidity_2m"`
		WindSpeed10m     float64 `json:"wind_speed_10m"`
		WindDirection10m int     `json:"wind_direction_10m"`
		WeatherCode      int     `json:"weather_code"`
		IsDay            int     `json:"is_day"`
		Precipitation    float64 `json:"precipitation"`
		CloudCover       int     `json:"cloud_cover"`
		SurfacePressure  float64 `json:"surface_pressure"`
	} `json:"current"`
	Hourly struct {
		Time             []string  `json:"time"`
		Temperature2m    []float64 `json:"temperature_2m"`
		ApparentTemp     []float64 `json:"apparent_temperature"`
		RelativeHumidity []int     `json:"relative_humidity_2m"`
		Precipitation    []float64 `json:"precipitation"`
		WeatherCode      []int     `json:"weather_code"`
		WindSpeed10m     []float64 `json:"wind_speed_10m"`
		WindDirection10m []int     `json:"wind_direction_10m"`
		CloudCover       []int     `json:"cloud_cover"`
		Visibility       []float64 `json:"visibility"`
		UVIndex          []float64 `json:"uv_index"`
	} `json:"hourly"`
	Daily struct {
		Time              []string  `json:"time"`
		WeatherCode       []int     `json:"weather_code"`
		Temperature2mMax  []float64 `json:"temperature_2m_max"`
		Temperature2mMin  []float64 `json:"temperature_2m_min"`
		Sunrise           []string  `json:"sunrise"`
		Sunset            []string  `json:"sunset"`
		PrecipitationSum  []float64 `json:"precipitation_sum"`
		PrecipProbMax     []int     `json:"precipitation_probability_max"`
		WindSpeed10mMax   []float64 `json:"wind_speed_10m_max"`
		WindDirection10m  []int     `json:"wind_direction_10m_dominant"`
		UVIndexMax        []float64 `json:"uv_index_max"`
	} `json:"daily"`
}

func FetchLocation() (Location, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://ip-api.com/json/?fields=status,city,regionName,country,lat,lon")
	if err != nil {
		return Location{}, fmt.Errorf("geolocation request failed: %w", err)
	}
	defer resp.Body.Close()

	var geo geoResponse
	if err := json.NewDecoder(resp.Body).Decode(&geo); err != nil {
		return Location{}, fmt.Errorf("failed to decode geolocation: %w", err)
	}
	if geo.Status != "success" {
		return Location{}, fmt.Errorf("geolocation failed with status: %s", geo.Status)
	}

	return Location{
		City:    geo.City,
		Region:  geo.RegionName,
		Country: geo.Country,
		Lat:     geo.Lat,
		Lon:     geo.Lon,
	}, nil
}

func FetchWeather(loc Location) (WeatherData, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f"+
			"&current=temperature_2m,apparent_temperature,relative_humidity_2m,wind_speed_10m,wind_direction_10m,weather_code,is_day,precipitation,cloud_cover,surface_pressure"+
			"&hourly=temperature_2m,apparent_temperature,relative_humidity_2m,precipitation,weather_code,wind_speed_10m,wind_direction_10m,cloud_cover,visibility,uv_index"+
			"&daily=weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset,precipitation_sum,precipitation_probability_max,wind_speed_10m_max,wind_direction_10m_dominant,uv_index_max"+
			"&temperature_unit=fahrenheit&wind_speed_unit=mph&precipitation_unit=inch"+
			"&timezone=auto&forecast_days=7",
		loc.Lat, loc.Lon,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return WeatherData{}, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()

	var raw openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return WeatherData{}, fmt.Errorf("failed to decode weather data: %w", err)
	}

	data := WeatherData{
		Location: loc,
		Current: CurrentWeather{
			Temperature:   raw.Current.Temperature2m,
			FeelsLike:     raw.Current.ApparentTemp,
			Humidity:      raw.Current.RelativeHumidity,
			WindSpeed:     raw.Current.WindSpeed10m,
			WindDirection: raw.Current.WindDirection10m,
			WeatherCode:   raw.Current.WeatherCode,
			IsDay:         raw.Current.IsDay == 1,
			Precipitation: raw.Current.Precipitation,
			CloudCover:    raw.Current.CloudCover,
			Pressure:      raw.Current.SurfacePressure,
		},
	}

	for i, t := range raw.Hourly.Time {
		h := HourlyForecast{Time: t}
		if i < len(raw.Hourly.Temperature2m) {
			h.Temperature = raw.Hourly.Temperature2m[i]
		}
		if i < len(raw.Hourly.ApparentTemp) {
			h.FeelsLike = raw.Hourly.ApparentTemp[i]
		}
		if i < len(raw.Hourly.RelativeHumidity) {
			h.Humidity = raw.Hourly.RelativeHumidity[i]
		}
		if i < len(raw.Hourly.Precipitation) {
			h.Precipitation = raw.Hourly.Precipitation[i]
		}
		if i < len(raw.Hourly.WeatherCode) {
			h.WeatherCode = raw.Hourly.WeatherCode[i]
		}
		if i < len(raw.Hourly.WindSpeed10m) {
			h.WindSpeed = raw.Hourly.WindSpeed10m[i]
		}
		if i < len(raw.Hourly.WindDirection10m) {
			h.WindDirection = raw.Hourly.WindDirection10m[i]
		}
		if i < len(raw.Hourly.CloudCover) {
			h.CloudCover = raw.Hourly.CloudCover[i]
		}
		if i < len(raw.Hourly.Visibility) {
			h.Visibility = raw.Hourly.Visibility[i]
		}
		if i < len(raw.Hourly.UVIndex) {
			h.UVIndex = raw.Hourly.UVIndex[i]
		}
		data.Hourly = append(data.Hourly, h)
	}

	for i, t := range raw.Daily.Time {
		d := DailyForecast{Date: t}
		if i < len(raw.Daily.WeatherCode) {
			d.WeatherCode = raw.Daily.WeatherCode[i]
		}
		if i < len(raw.Daily.Temperature2mMax) {
			d.TempMax = raw.Daily.Temperature2mMax[i]
		}
		if i < len(raw.Daily.Temperature2mMin) {
			d.TempMin = raw.Daily.Temperature2mMin[i]
		}
		if i < len(raw.Daily.Sunrise) {
			d.Sunrise = raw.Daily.Sunrise[i]
		}
		if i < len(raw.Daily.Sunset) {
			d.Sunset = raw.Daily.Sunset[i]
		}
		if i < len(raw.Daily.PrecipitationSum) {
			d.PrecipitationSum = raw.Daily.PrecipitationSum[i]
		}
		if i < len(raw.Daily.PrecipProbMax) {
			d.PrecipProb = raw.Daily.PrecipProbMax[i]
		}
		if i < len(raw.Daily.WindSpeed10mMax) {
			d.WindSpeedMax = raw.Daily.WindSpeed10mMax[i]
		}
		if i < len(raw.Daily.WindDirection10m) {
			d.WindDirection = raw.Daily.WindDirection10m[i]
		}
		if i < len(raw.Daily.UVIndexMax) {
			d.UVIndexMax = raw.Daily.UVIndexMax[i]
		}
		data.Daily = append(data.Daily, d)
	}

	return data, nil
}

func WeatherDescription(code int) string {
	switch code {
	case 0:
		return "Clear sky"
	case 1:
		return "Mainly clear"
	case 2:
		return "Partly cloudy"
	case 3:
		return "Overcast"
	case 45, 48:
		return "Foggy"
	case 51, 53, 55:
		return "Drizzle"
	case 56, 57:
		return "Freezing drizzle"
	case 61, 63, 65:
		return "Rain"
	case 66, 67:
		return "Freezing rain"
	case 71, 73, 75:
		return "Snowfall"
	case 77:
		return "Snow grains"
	case 80, 81, 82:
		return "Rain showers"
	case 85, 86:
		return "Snow showers"
	case 95:
		return "Thunderstorm"
	case 96, 99:
		return "Thunderstorm w/ hail"
	default:
		return "Unknown"
	}
}

func WeatherIcon(code int, isDay bool) string {
	switch {
	case code == 0:
		if isDay {
			return "☀️"
		}
		return "🌙"
	case code <= 3:
		if isDay {
			return "⛅"
		}
		return "☁️"
	case code <= 48:
		return "🌫️"
	case code <= 57:
		return "🌦️"
	case code <= 67:
		return "🌧️"
	case code <= 77:
		return "🌨️"
	case code <= 82:
		return "🌧️"
	case code <= 86:
		return "🌨️"
	case code >= 95:
		return "⛈️"
	default:
		return "❓"
	}
}

type historicalResponse struct {
	Daily struct {
		Time             []string  `json:"time"`
		PrecipitationSum []float64 `json:"precipitation_sum"`
	} `json:"daily"`
}

func FetchHistoricalPrecip(loc Location) ([]HistoricalPrecip, error) {
	end := time.Now().AddDate(0, 0, -1)
	start := end.AddDate(0, 0, -29)

	url := fmt.Sprintf(
		"https://archive-api.open-meteo.com/v1/archive?latitude=%.4f&longitude=%.4f"+
			"&daily=precipitation_sum&precipitation_unit=inch&timezone=auto"+
			"&start_date=%s&end_date=%s",
		loc.Lat, loc.Lon,
		start.Format("2006-01-02"),
		end.Format("2006-01-02"),
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("historical precip request failed: %w", err)
	}
	defer resp.Body.Close()

	var raw historicalResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode historical precip: %w", err)
	}

	var result []HistoricalPrecip
	for i, t := range raw.Daily.Time {
		p := 0.0
		if i < len(raw.Daily.PrecipitationSum) {
			p = raw.Daily.PrecipitationSum[i]
		}
		result = append(result, HistoricalPrecip{Date: t, Precipitation: p})
	}
	return result, nil
}

func WindDirectionStr(deg int) string {
	dirs := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE", "S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	idx := ((deg + 11) % 360) / 22
	if idx < len(dirs) {
		return dirs[idx]
	}
	return "N"
}
