# Weather Report

A terminal UI weather app built in Go. Displays current conditions, a 7-day forecast, hourly details, and a 30-day precipitation history with bar charts — all from your terminal.

Weather data is fetched from [Open-Meteo](https://open-meteo.com/) (free, no API key required). Your location is auto-detected via IP geolocation.

## Features

- **Current Weather** — temperature, feels like, humidity, wind, precipitation, cloud cover, pressure, sunrise/sunset, UV index
- **7-Day Forecast** — daily high/low, conditions, rain probability, wind speed
- **Hourly Forecast** — next 24 hours with temperature, humidity, precipitation, and wind
- **Precipitation History** — scrollable 30-day daily precipitation bar chart with a color-coded legend (light / moderate / heavy)

All data uses US units (Fahrenheit, mph, inches).

## Requirements

- Go 1.21 or later

## Installation

```sh
git clone https://github.com/jeffreyholland/weather-report.git
cd weather-report
go build -o weather-report .
./weather-report
```

Or run directly:

```sh
go run .
```

## Controls

| Key                        | Action        |
| -------------------------- | ------------- |
| `tab` / `shift+tab`       | Switch tabs   |
| `j` / `down` / `ctrl+n`   | Scroll down   |
| `k` / `up` / `ctrl+p`     | Scroll up     |
| `r`                        | Refresh data  |
| `q` / `ctrl+c`            | Quit          |

Scrolling is available on the Hourly and Precip tabs. A visual bell (red flash on the frame, tab, and header) indicates when you've reached the end of the list.

## Project Structure

```
weather-report/
  main.go                     Entry point
  internal/
    weather/client.go          Open-Meteo API client and geolocation
    ui/ui.go                   TUI (bubbletea + lipgloss)
```

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
- [bubbles](https://github.com/charmbracelet/bubbles) — TUI components (help, key bindings)

## Data Sources

- **Weather**: [Open-Meteo Forecast API](https://open-meteo.com/en/docs)
- **Historical Precipitation**: [Open-Meteo Archive API](https://open-meteo.com/en/docs/historical-weather-api)
- **Geolocation**: [ip-api.com](http://ip-api.com/)
