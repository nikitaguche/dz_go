package main

import (
	"demo/weather/geo"
	"demo/weather/weather"
	"flag"
	"fmt"
)

func main() {
	city := flag.String("city", "", "Город пользователя")
	format := flag.Int("format", 4, "Формат вывода погоды")
	flag.Parse()
	//fmt.Println(*city)
	//fmt.Println(*format)
	GeoData, err := geo.GetMyLocation(*city)
	if err != nil {
		fmt.Println(err.Error())
	}
	//fmt.Println(GeoData)
	weatherData := weather.GetWeather(*GeoData, *format)
	fmt.Println(weatherData)

}
