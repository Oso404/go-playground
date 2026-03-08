package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"sync"
	"time"
)

type City struct {
	Latitude  float32 `json:"lat"`
	Longitude float32 `json:"lon"`
}

type WeatherData struct {
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
		SeaLevel  int     `json:"sea_level"`
		GrndLevel int     `json:"grnd_level"`
	} `json:"main"`
}

type Weather struct {
	Main string `json:"main"`
}

const API_KEY string = "6380f24d9b53a9d7ca3689252d37e867"

/*
what are channels?
core feature of concurrency
allow goroutines to communicate safely by sending and
*/

func main() {
	cities := []string{"Passaic", "Toronto", "Tokyo"}
	startNow := time.Now()
	var wg sync.WaitGroup
	var ch = make(chan int, 3)
	wg.Add(len(cities))
	for index, city := range cities {
		go func() {
			defer wg.Done()
			ch <- index
			lat, lon, _ := get_coordinates(city)
			fmt.Printf("%s's coordinates are %f and %f\n", city, lat, lon)
			temp, _ := get_weather(lat, lon)
			fmt.Printf("%s's current temperatures is %f degrees\n", city, temp)
		}()
	}
	wg.Wait()
	close(ch)
	for i := range ch {
		fmt.Println(i)
	}
	fmt.Printf("WaitGroup procedure lasted %f seconds", time.Since(startNow).Seconds())

}

func get_weather(lat float32, lon float32) (float32, error) {
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&appid=%s", lat, lon, API_KEY)
	if resp, err := http.Get(url); err != nil {
		return 0, err
	} else {
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		var data WeatherData
		if err := json.Unmarshal(body, &data); err != nil {
			return 0, err
		}
		main := data.Main.Temp
		return float32(main), nil
	}
}

func get_coordinates(city string) (float32, float32, error) {
	url := fmt.Sprintf("http://api.openweathermap.org/geo/1.0/direct?q=%s&appid=%s", city, API_KEY)
	/*
		returns a slice of objects
	*/
	if resp, err := http.Get(url); err != nil {
		fmt.Println("Error retrieving data...")
		return 0, 0, err
	} else {
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Error reading body")
			return 0, 0, err
		}
		defer resp.Body.Close()
		/*
			retrieving json data
			1. create a struct with fields we want and specify json field...unmarshal into struct will assign values automatically
			2. create a map with interface for dynamic fields
		*/
		var cities []City
		if err := json.Unmarshal(body, &cities); err != nil {
			fmt.Println("Error destructing JSON")
			return 0, 0, err
		}
		if len(cities) == 0 {
			return 0, 0, fmt.Errorf("no cities found")
		}
		return cities[0].Latitude, cities[0].Longitude, nil

	}

}
