package main


import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
)

type WeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp float64 `json:"temp"`
	} `json:"main"`
}


func fetchWeather(city string, apiKey string, wg *sync.WaitGroup) {
	// Signal that this Goroutine is finished when the function ends
	defer wg.Done()


	url := fmt.Sprintf("http://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)

