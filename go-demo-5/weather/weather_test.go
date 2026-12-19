package weather_test

import (
	"demo/weather/geo"
	"demo/weather/weather"
	"strings"
	"testing"
)

func TestGetWeather(t *testing.T) {
expected := "Moscow"
geoData := geo.GeoData{
	City: expected,
}
format := 4
result := weather.GetWeather(geoData, format)
if !strings.Contains(result, expected){
	t.Errorf("Ожидалось: %v, Получили: %v", expected, result)
}
}
