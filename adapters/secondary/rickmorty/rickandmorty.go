package rickandmorty

import (
	"1337b04rd/domain/entities"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
)

type RickAndMortyClient struct {
	client *http.Client
}

func NewRickAndMortyClient() *RickAndMortyClient {
	return &RickAndMortyClient{client: &http.Client{}}
}

type characterResponse struct {
	Info struct {
		Count int `json:"count"`
	} `json:"info"`
	Results []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	} `json:"results"`
}

func (c *RickAndMortyClient) GetRandomCharacter(ctx context.Context) (*entities.Character, error) {
	// Get total character count
	resp, err := c.client.Get("https://rickandmortyapi.com/api/character")
	if err != nil {
		slog.Error("Failed to fetch characters", "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	var charResp characterResponse
	if err := json.NewDecoder(resp.Body).Decode(&charResp); err != nil {
		slog.Error("Failed to decode character response", "error", err)
		return nil, err
	}

	// Pick random character ID (1 to count, e.g., 826)
	randID := rand.Intn(charResp.Info.Count) + 1
	resp, err = c.client.Get(fmt.Sprintf("https://rickandmortyapi.com/api/character/%d", randID))
	if err != nil {
		slog.Error("Failed to fetch character", "id", randID, "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	var character struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&character); err != nil {
		slog.Error("Failed to decode character", "id", randID, "error", err)
		return nil, err
	}

	slog.Info("Fetched character", "id", character.ID, "name", character.Name)
	return &entities.Character{
		ID:       character.ID,
		Name:     character.Name,
		ImageURL: character.Image,
	}, nil
}
