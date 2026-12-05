// O agente de IA do workshop, feito com o ADK (Agent Development Kit) para Go.
// Roda no Cloud Run e usa o Gemini pela Vertex AI.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
)

func mustEnv(name string) string {
	v := os.Getenv(name)
	if v == "" {
		log.Fatalf("%s não definida", name)
	}
	return v
}

func main() {
	ctx := context.Background()

	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = "gemini-3.1-flash-lite"
	}
	// Local do endpoint da Vertex AI. "global" tem os modelos Gemini mais novos.
	location := os.Getenv("GOOGLE_CLOUD_LOCATION")
	if location == "" {
		location = "global"
	}

	a, err := newCloudAgent(ctx, mustEnv("GOOGLE_CLOUD_PROJECT"), location, model)
	if err != nil {
		log.Fatalf("erro ao criar o agente: %v", err)
	}
	answerer, err := newADKAnswerer(a)
	if err != nil {
		log.Fatalf("erro ao criar o runner: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("agente ouvindo na porta %s (modelo %s)", port, model)
	if err := http.ListenAndServe(":"+port, newServer(answerer)); err != nil {
		log.Fatalf("erro no servidor: %v", err)
	}
}
