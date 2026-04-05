package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/KvJellyBean/pokedex/internal/pokecache"
)

type MapResponse struct {
	Count    int          `json:"count"`
	Next     string       `json:"next"`
	Previous string       `json:"previous"`
	Results  []JsonDetail `json:"results"`
}

type LocationAreaResponse struct {
	PokemonEncounters []EncounterResponse `json:"pokemon_encounters"`
}

type EncounterResponse struct {
	Pokemon PokemonEncounter `json:"pokemon"`
}

type CatchResponse struct {
	Name           string         `json:"name"`
	Height         int            `json:"height"`
	Weight         int            `json:"weight"`
	Stats          []PokemonStats `json:"stats"`
	Types          []PokemonTypes `json:"types"`
	BaseExperience int            `json:"base_experience"`
}

type JsonDetail struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonEncounter struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonStats struct {
	BaseStat     int        `json:"base_stat"`
	StatusDetail JsonDetail `json:"stat"`
}

type PokemonTypes struct {
	TypeDetail JsonDetail `json:"type"`
}

var cachePokemap *pokecache.Cache

func init() {
	cachePokemap = pokecache.NewCache(5 * time.Minute)
}

func callApi(url string) ([]byte, error) {
	if dataCache, ok := cachePokemap.Get(url); ok {
		return dataCache, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return []byte{}, err
	}
	defer res.Body.Close()

	bodyData, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, err
	}

	cachePokemap.Add(url, bodyData)

	return bodyData, nil
}

func GetMap(url string) (MapResponse, error) {
	byteMapData, err := callApi(url)
	if err != nil {
		return MapResponse{}, err
	}

	var mapData MapResponse
	if err := json.Unmarshal(byteMapData, &mapData); err != nil {
		return MapResponse{}, err
	}

	return mapData, nil
}

func GetExploreMap(area string) ([]EncounterResponse, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + area
	byteMapData, err := callApi(url)
	if err != nil {
		return []EncounterResponse{}, err
	}
	var encountersResponse LocationAreaResponse
	if err := json.Unmarshal(byteMapData, &encountersResponse); err != nil {
		return []EncounterResponse{}, err
	}

	return encountersResponse.PokemonEncounters, nil
}

func GetPokemon(pokemonName string) (CatchResponse, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName
	byteMapData, err := callApi(url)
	if err != nil {
		return CatchResponse{}, err
	}
	var catchResponse CatchResponse
	if err := json.Unmarshal(byteMapData, &catchResponse); err != nil {
		return CatchResponse{}, err
	}

	return catchResponse, nil
}
