package api

import (

)

type APIResults struct {
		Next     *string `json:"next"`
		Previous *string `json:"previous"`
		Areas  []struct {
			Name string
			Url  string
		} `json:"results"`
	}
