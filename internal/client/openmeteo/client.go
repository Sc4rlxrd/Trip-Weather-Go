package openmeteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

const (
	DefaultGeocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
	DefaultForecastURL  = "https://api.open-meteo.com/v1/forecast"
)

var ErrLocationNotFound = errors.New("openmeteo: location not found")

type Client struct {
	http         *http.Client
	geocodingURL string
	forecastURL  string
}

// As URLs são parâmetros para o httptest apontar para um servidor falso.
func New(httpClient *http.Client, geocodingURL, forecastURL string) *Client {
	return &Client{http: httpClient, geocodingURL: geocodingURL, forecastURL: forecastURL}
}

func (c *Client) Geocode(ctx context.Context, destination string) (model.Location, error) {
	// A API busca só pelo nome: "Angra dos Reis, RJ" vira "Angra dos Reis".
	name, _, _ := strings.Cut(destination, ",")
	q := url.Values{
		"name":     {strings.TrimSpace(name)},
		"count":    {"1"},
		"language": {"pt"},
		"format":   {"json"},
	}

	var body struct {
		Results []struct {
			Name      string  `json:"name"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
			Country   string  `json:"country"`
			Admin1    string  `json:"admin1"`
		} `json:"results"`
	}
	if err := c.getJSON(ctx, c.geocodingURL, q, &body); err != nil {
		return model.Location{}, fmt.Errorf("geocoding %q: %w", destination, err)
	}
	if len(body.Results) == 0 {
		return model.Location{}, ErrLocationNotFound
	}
	r := body.Results[0]
	return model.Location{
		City: r.Name, State: r.Admin1, Country: r.Country,
		Latitude: r.Latitude, Longitude: r.Longitude,
	}, nil
}

func (c *Client) Forecast(ctx context.Context, lat, lon float64, start, end time.Time) ([]model.DailyForecast, error) {
	q := url.Values{
		"latitude":   {strconv.FormatFloat(lat, 'f', 4, 64)},
		"longitude":  {strconv.FormatFloat(lon, 'f', 4, 64)},
		"daily":      {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,precipitation_sum,wind_speed_10m_max,wind_gusts_10m_max"},
		"timezone":   {"auto"},
		"start_date": {start.Format(time.DateOnly)},
		"end_date":   {end.Format(time.DateOnly)},
	}

	// Ponteiros porque a API devolve null fora do horizonte; float64 viraria 0 em silêncio.
	var body struct {
		Daily struct {
			Time        []string   `json:"time"`
			WeatherCode []*float64 `json:"weather_code"`
			TempMax     []*float64 `json:"temperature_2m_max"`
			TempMin     []*float64 `json:"temperature_2m_min"`
			PrecipProb  []*float64 `json:"precipitation_probability_max"`
			PrecipSum   []*float64 `json:"precipitation_sum"`
			WindMax     []*float64 `json:"wind_speed_10m_max"`
			GustsMax    []*float64 `json:"wind_gusts_10m_max"`
		} `json:"daily"`
	}
	if err := c.getJSON(ctx, c.forecastURL, q, &body); err != nil {
		return nil, fmt.Errorf("forecast: %w", err)
	}

	d := body.Daily
	n := len(d.Time)
	for _, l := range [...]int{len(d.WeatherCode), len(d.TempMax), len(d.TempMin),
		len(d.PrecipProb), len(d.PrecipSum), len(d.WindMax), len(d.GustsMax)} {
		if l != n {
			return nil, errors.New("forecast: arrays com tamanhos diferentes")
		}
	}

	out := make([]model.DailyForecast, 0, n)
	for i, s := range d.Time {
		if d.WeatherCode[i] == nil { // sem dado para o dia
			continue
		}
		date, err := time.Parse(time.DateOnly, s)
		if err != nil {
			return nil, fmt.Errorf("forecast: data inválida %q: %w", s, err)
		}
		out = append(out, model.DailyForecast{
			Date:          date,
			WeatherCode:   int(*d.WeatherCode[i]),
			TempMax:       val(d.TempMax[i]),
			TempMin:       val(d.TempMin[i]),
			PrecipProbMax: int(val(d.PrecipProb[i])),
			PrecipSum:     val(d.PrecipSum[i]),
			WindSpeedMax:  val(d.WindMax[i]),
			WindGustsMax:  val(d.GustsMax[i]),
		})
	}
	return out, nil
}

func val(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

func (c *Client) getJSON(ctx context.Context, endpoint string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var e struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&e)
		return fmt.Errorf("status %d: %s", resp.StatusCode, e.Reason)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
