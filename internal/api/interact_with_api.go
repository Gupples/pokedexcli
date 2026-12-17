package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type APIResults struct {
		Next     *string `json:"next"`
		Previous *string `json:"previous"`
		Areas  []struct {
			Name string
			Url  string
		} `json:"results"`
	}

func GetAPIResults(url string) (APIResults, error) {
	res, err := http.Get(url)
	if err != nil {
		return APIResults{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return APIResults{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return APIResults{}, fmt.Errorf("Response failed with status code: %v and\nbody: %s\n", res.StatusCode, body)
	}

	// Unmarshal body
	var results APIResults
	err = json.Unmarshal(body, &results)
	if err != nil {
		return APIResults{}, fmt.Errorf("Error unmarshalling data: %v", err)
	}
	return results, nil
}
