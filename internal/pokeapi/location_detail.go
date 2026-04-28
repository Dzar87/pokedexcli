package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (c *Client) GetLocation(locationName string) (LocationArea, error) {
	if locationName == "" {
		return LocationArea{}, errors.New("no locationName provided")
	}
	url := baseURL + "/location-area/" + locationName
	if data, ok := c.cache.Get(url); ok {
		locationArea := LocationArea{}
		if err := json.Unmarshal(data, &locationArea); err != nil {
			return LocationArea{}, err
		}
	}
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return LocationArea{}, err
	}
	defer response.Body.Close()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return LocationArea{}, err
	}

	locationArea := LocationArea{}
	if err := json.Unmarshal(data, &locationArea); err != nil {
		return LocationArea{}, err
	}
	c.cache.Add(url, data)
	return locationArea, nil
}
