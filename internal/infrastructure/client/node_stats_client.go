package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/interseguro/qr-api/internal/domain"
)

// Implementa domain.StatsPublisher comunicándose por HTTP con la API en Node
type NodeStatsClient struct {
	baseURL    string
	httpClient *http.Client
}

// Crea un cliente hacia la API de estadísticas.
func NewNodeStatsClient(baseURL string) *NodeStatsClient {
	return &NodeStatsClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

type statsRequest struct {
	Matrices map[string]domain.Matrix `json:"matrices"`
}

// Envía las matrices Q y R a la API en Node y retorna las estadísticas calculadas
func (c *NodeStatsClient) PublishAndGetStats(matrices map[string]domain.Matrix, authToken string) (domain.StatsResponse, error) {
	payload, err := json.Marshal(statsRequest{Matrices: matrices})
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("no se pudo serializar la solicitud: %w", err)
	}

	url := c.baseURL + "/api/v1/stats"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("no se pudo construir la solicitud: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("no se pudo contactar la API de estadísticas en %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.StatsResponse{}, fmt.Errorf("la API de estadísticas respondió con estado %d", resp.StatusCode)
	}

	var stats domain.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return domain.StatsResponse{}, fmt.Errorf("no se pudo decodificar la respuesta de estadísticas: %w", err)
	}
	return stats, nil
}
