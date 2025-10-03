package client

import (
	"bytes"
	"io"
	"net/http"
	"reflect"
	"testing"
)

type MockHTTPClient struct {
	GetFunc func(url string) (*http.Response, error)
}

func (m *MockHTTPClient) Get(url string) (*http.Response, error) {
	return m.GetFunc(url)
}

func TestGetPokemonByLocation(t *testing.T) {
	mockResponse := `{
		"pokemon_encounters": [
			{
				"pokemon": {
					"name": "pikachu", 
					"url": "https://pokeapi.co/api/v2/pokemon/25/"
				},
				"version_details": []
			}
		]
	}`

	mockClient := &MockHTTPClient{
		GetFunc: func(url string) (*http.Response, error) {
			// Verify the URL is correct
			expectedURL := "https://pokeapi.co/api/v2/location-area/canalave-city-area"
			if url != expectedURL {
				t.Errorf("expected URL %s, got %s", expectedURL, url)
			}

			// Return mock response
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(bytes.NewBufferString(mockResponse)),
			}, nil
		},
	}
	
	t.Run("Get Pokemon", func(t *testing.T) {
		baseURL := "https://pokeapi.co/api/v2/location-area"
		location := "canalave-city-area"

		pokemon, err := GetPokemonByLocation(mockClient, baseURL, location)

		if err != nil {
			t.Fatalf("expected no error but got err: %v", err)
		}

		if len(pokemon) != 1 {
			t.Errorf("expected 1 pokemon, got %d", len(pokemon))
		}

		if pokemon[0].Name != "pikachu" {
			t.Errorf("expected pikachu, got %s", pokemon[0].Name)
		}

		expected := []Pokemon{
			{Name: "pikachu", URL: "https://pokeapi.co/api/v2/pokemon/25/"},
		}
	
		if !reflect.DeepEqual(pokemon, expected) {
			t.Errorf("got %v, want %v", pokemon, expected)
		}
	})
}
