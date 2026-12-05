package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"google.golang.org/api/idtoken"
)

// agentError representa uma resposta de erro do agente.
type agentError struct {
	status  int
	message string
}

func (e *agentError) Error() string {
	return fmt.Sprintf("agente respondeu %d: %s", e.status, e.message)
}

// httpAgentClient chama o serviço do agente por HTTP.
type httpAgentClient struct {
	baseURL string
	client  *http.Client
}

// newHTTPAgentClient cria um cliente que envia um ID token do Google em cada
// chamada. É assim que o Cloud Run sabe que quem chama é a service account da API.
func newHTTPAgentClient(ctx context.Context, agentURL string) (*httpAgentClient, error) {
	client, err := idtoken.NewClient(ctx, agentURL)
	if err != nil {
		return nil, fmt.Errorf("criando cliente com ID token: %w", err)
	}
	client.Timeout = 15 * time.Second
	return &httpAgentClient{baseURL: strings.TrimRight(agentURL, "/"), client: client}, nil
}

func (c *httpAgentClient) Ask(ctx context.Context, question string) (string, error) {
	payload, err := json.Marshal(map[string]string{"question": question})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/ask", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out struct {
		Answer string `json:"answer"`
		Error  string `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)

	if resp.StatusCode != http.StatusOK {
		return "", &agentError{status: resp.StatusCode, message: out.Error}
	}
	return out.Answer, nil
}
