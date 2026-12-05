package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

// Answerer gera a resposta para uma pergunta.
type Answerer interface {
	Answer(ctx context.Context, question string) (string, error)
}

// errQuota indica que a cota do Gemini do projeto acabou (HTTP 429).
var errQuota = errors.New("cota do Gemini esgotada")

// isQuotaError reconhece os erros de cota que o Vertex AI devolve.
func isQuotaError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "429") || strings.Contains(msg, "RESOURCE_EXHAUSTED") ||
		strings.Contains(strings.ToLower(msg), "resource exhausted")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// newServer expõe o agente por HTTP: POST /ask {"question": "..."}.
func newServer(a Answerer) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /ask", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Question string `json:"question"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "corpo inválido"})
			return
		}
		question := strings.TrimSpace(req.Question)
		if question == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a pergunta não pode ser vazia"})
			return
		}

		answer, err := a.Answer(r.Context(), question)
		switch {
		case errors.Is(err, errQuota):
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "cota do Gemini esgotada no seu projeto, tente de novo em instantes"})
		case err != nil:
			log.Printf("erro ao gerar resposta: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro ao gerar resposta"})
		default:
			writeJSON(w, http.StatusOK, map[string]string{"answer": answer})
		}
	})

	return mux
}
