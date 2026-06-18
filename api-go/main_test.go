package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"reto-interseguro/api-go/internal/auth"
	"reto-interseguro/api-go/internal/client"
	"reto-interseguro/api-go/internal/handlers"
)

const testSecret = "test-secret"

// mockStats implementa handlers.StatsFetcher para no depender de la Stats API real.
type mockStats struct {
	received []client.NamedMatrix
}

func (m *mockStats) FetchStatistics(matrices []client.NamedMatrix) (json.RawMessage, error) {
	m.received = matrices
	return json.RawMessage(`{"max":6,"min":1,"average":3.5,"sum":21,"count":6}`), nil
}

func newTestApp(stats handlers.StatsFetcher) *handlers.Handler {
	return &handlers.Handler{
		JWTSecret: testSecret,
		AuthUser:  "admin",
		AuthPass:  "admin123",
		Stats:     stats,
	}
}

func TestLoginSuccess(t *testing.T) {
	app := NewApp(newTestApp(&mockStats{}), testSecret)
	body := `{"username":"admin","password":"admin123"}`
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", resp.StatusCode)
	}
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	if out["token"] == nil {
		t.Fatal("la respuesta no contiene token")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	app := NewApp(newTestApp(&mockStats{}), testSecret)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"username":"x","password":"y"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401", resp.StatusCode)
	}
}

func TestProcessRequiresAuth(t *testing.T) {
	app := NewApp(newTestApp(&mockStats{}), testSecret)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/process", bytes.NewBufferString(`{"matrix":[[1,2],[3,4]]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401 sin token", resp.StatusCode)
	}
}

func TestProcessFlow(t *testing.T) {
	mock := &mockStats{}
	app := NewApp(newTestApp(mock), testSecret)
	token, _ := auth.GenerateToken(testSecret, "admin")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/process", bytes.NewBufferString(`{"matrix":[[1,2,3],[4,5,6]]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, esperado 200. body = %s", resp.StatusCode, raw)
	}

	var out struct {
		Rotated [][]float64 `json:"rotated"`
		QR      struct {
			Q [][]float64 `json:"Q"`
			R [][]float64 `json:"R"`
		} `json:"qr"`
		Statistics map[string]any `json:"statistics"`
	}
	json.NewDecoder(resp.Body).Decode(&out)

	// La rotación 90° de [[1,2,3],[4,5,6]] debe ser [[4,1],[5,2],[6,3]].
	want := [][]float64{{4, 1}, {5, 2}, {6, 3}}
	for i := range want {
		for j := range want[i] {
			if out.Rotated[i][j] != want[i][j] {
				t.Fatalf("rotated[%d][%d] = %v, esperado %v", i, j, out.Rotated[i][j], want[i][j])
			}
		}
	}
	if out.Statistics["sum"] == nil {
		t.Fatal("la respuesta no incluye estadísticas")
	}
	// La Matrix API debe enviar 4 matrices (original, rotated, Q, R) a la Stats API.
	if len(mock.received) != 4 {
		t.Fatalf("se enviaron %d matrices a la Stats API, esperado 4", len(mock.received))
	}
}

func TestProcessInvalidMatrix(t *testing.T) {
	app := NewApp(newTestApp(&mockStats{}), testSecret)
	token, _ := auth.GenerateToken(testSecret, "admin")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/process", bytes.NewBufferString(`{"matrix":[[1,2],[3]]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, esperado 400 por matriz no rectangular", resp.StatusCode)
	}
}
