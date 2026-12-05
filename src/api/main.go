// A API pública do workshop: recebe perguntas, repassa para o agente de IA
// e guarda o histórico no Firestore.
package main

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
)

func main() {
	ctx := context.Background()

	agentURL := os.Getenv("AGENT_URL")
	if agentURL == "" {
		log.Fatal("AGENT_URL não definida")
	}
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if projectID == "" {
		log.Fatal("GOOGLE_CLOUD_PROJECT não definida")
	}

	agent, err := newHTTPAgentClient(ctx, agentURL)
	if err != nil {
		log.Fatalf("erro ao criar cliente do agente: %v", err)
	}

	fs, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		log.Fatalf("erro ao conectar no Firestore: %v", err)
	}
	defer fs.Close()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	app := newApp(agent, &firestoreHistory{client: fs})
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("erro ao iniciar o servidor: %v", err)
	}
}
