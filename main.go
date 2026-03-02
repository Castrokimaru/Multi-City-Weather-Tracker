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

 resp, err := http.Get(url)
 if err != nil {
	fmt.Printf("Error fetching %s: %v\n", city, err)
	return
}
defer resp.Body.Close()
// Decode the JSON response
var data WeatherResponse
if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
	fmt.Printf("Error decoding %s: %v\n", city, err)
	return
}
// result
fmt.Printf("🌍 %-12s: %.1f°C\n", data.Name, data.Main.Temp)

}

func main() {
	apiKey := "2e65493d6d0ff6583bb1b0dbd85d735d"
	cities := []string{"London", "Tokyo", "Nairobi", "New York", "Paris"}


	var wg sync.WaitGroup


	fmt.Println("Fetching weather for multiple cities simultaneously...")
	fmt.Println("-----------------------------------------------")


	for _, city := range cities {
		wg.Add(1)            // Increment the counter for each city
		go fetchWeather(city, apiKey, &wg) // Launch as a Goroutine
	}


	wg.Wait() // Block here until all wg.Done() calls are made
	fmt.Println("-----------------------------------------------")
	fmt.Println("All reports gathered.")
}