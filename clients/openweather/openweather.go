package openweather

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type OpenWeatherClient struct {
	apiKey string
}

// Конструктор
func New(apiKey string) *OpenWeatherClient {
	return &OpenWeatherClient{
		apiKey: apiKey,
	}
}

// Метод для получения геокоординат
func (o *OpenWeatherClient) Coordinate(city string) (Coordinates, error) {
	url := "http://api.openweathermap.org/geo/1.0/direct?q=%s&limit=5&appid=%s"
	resp, err := http.Get(fmt.Sprintf(url, city, o.apiKey))
	if err != nil {
		return Coordinates{}, fmt.Errorf("Ошибка получения координатов %w", err)
	}
	if resp.StatusCode != 200 {
		return Coordinates{}, fmt.Errorf("Ошибка получения координатов %d", resp.StatusCode)
	}
	var coordinateResponse []Response
	err = json.NewDecoder(resp.Body).Decode(&coordinateResponse)
	if err != nil {
		return Coordinates{}, fmt.Errorf("Ошибка дессиреализации:%w", err)
	}
	if len(coordinateResponse) == 0 {
		return Coordinates{}, fmt.Errorf("Пустая структутура,нет координат")
	}
	return Coordinates{
		Lat: coordinateResponse[0].Lat,
		Lon: coordinateResponse[0].Lon,
	}, nil
}

// Получение погоды
func (o *OpenWeatherClient) Weather(lat, lon float64) (Weather, error) {
	url := "https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&appid=%s&units=metric"
	resp, err := http.Get(fmt.Sprintf(url, lat, lon, o.apiKey))
	fmt.Println(resp)
	if err != nil {
		return Weather{}, fmt.Errorf("Ошибка получения погоды: %w", err)
	}
	defer resp.Body.Close() // Не забывайте закрывать тело ответа

	if resp.StatusCode != 200 {
		return Weather{}, fmt.Errorf("Ошибка получения погоды %d", resp.StatusCode)
	}

	var weatherResponse WeatherResponse
	// Добавлено: декодирование JSON
	err = json.NewDecoder(resp.Body).Decode(&weatherResponse)
	if err != nil {
		return Weather{}, fmt.Errorf("Ошибка десериализации: %w", err)
	}
	fmt.Println(weatherResponse)

	return Weather{
		Temp: weatherResponse.Main.Temp,
	}, nil
}
