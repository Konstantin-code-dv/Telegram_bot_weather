package openweather

type Response struct {
	Lat float64 `json:"lat,omitempty"`
	Lon float64 `json:"lon,omitempty"`
}

type Coordinates struct {
	Lat float64 `json:"lat,omitempty"`
	Lon float64 `json:"lon,omitempty"`
}

// Структура приходящая в http ответе от сайта

type WeatherResponse struct {
	Main struct {
		Temp float64 `json:"temp"`
	} `json:"main"`
}

// Cтруктура которую возвращаем в функции - в ответе
type Weather struct {
	Temp        float64
	FeelsLike   float64
	Description string
	CityName    string
}
