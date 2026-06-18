// Package client encapsula la comunicación HTTP con la Stats API (API 2).
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"reto-interseguro/api-go/internal/auth"
)

// NamedMatrix asocia un nombre a una matriz para enviarla a la Stats API.
type NamedMatrix struct {
	Name string      `json:"name"`
	Data [][]float64 `json:"data"`
}

// StatsRequest es el payload que la Matrix API envía a la Stats API.
type StatsRequest struct {
	Matrices []NamedMatrix `json:"matrices"`
}

// StatsResponse refleja la respuesta de la Stats API.
type StatsResponse struct {
	Statistics json.RawMessage `json:"statistics"`
}

// StatsClient llama a la Stats API firmando un JWT de servicio en cada petición.
type StatsClient struct {
	baseURL    string
	jwtSecret  string
	httpClient *http.Client
}

// New crea un cliente apuntando a baseURL.
func New(baseURL, jwtSecret string) *StatsClient {
	return &StatsClient{
		baseURL:    baseURL,
		jwtSecret:  jwtSecret,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// FetchStatistics envía las matrices a la Stats API y devuelve sus estadísticas.
func (s *StatsClient) FetchStatistics(matrices []NamedMatrix) (json.RawMessage, error) {
	body, err := json.Marshal(StatsRequest{Matrices: matrices})
	if err != nil {
		return nil, fmt.Errorf("no se pudo serializar el payload: %w", err)
	}

	token, err := auth.GenerateToken(s.jwtSecret, "go-service")
	if err != nil {
		return nil, fmt.Errorf("no se pudo firmar el token de servicio: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, s.baseURL+"/api/v1/statistics", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("no se pudo construir la petición: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error al contactar la Stats API: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la Stats API respondió %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed StatsResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("respuesta inválida de la Stats API: %w", err)
	}
	return parsed.Statistics, nil
}
