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

