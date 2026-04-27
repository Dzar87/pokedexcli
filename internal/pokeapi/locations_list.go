package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	data, ok := c.cache.Get(url)
	if !ok {
		request, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return RespShallowLocations{}, err
		}

		response, err := c.httpClient.Do(request)
		if err != nil {
			return RespShallowLocations{}, err
		}
		defer response.Body.Close()

		fetchedData, err := io.ReadAll(response.Body)
		if err != nil {
			return RespShallowLocations{}, err
		}
		data = fetchedData
		c.cache.Add(url, data)
	}

	locationsResp := RespShallowLocations{}
	if err := json.Unmarshal(data, &locationsResp); err != nil {
		return RespShallowLocations{}, err
	}
	return locationsResp, nil
}
