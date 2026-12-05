package main

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// AgentClient é quem conversa com o serviço do agente de IA.
type AgentClient interface {
	Ask(ctx context.Context, question string) (string, error)
}

// HistoryStore guarda e lista as perguntas já feitas.
type HistoryStore interface {
	Save(ctx context.Context, e Entry) error
	List(ctx context.Context, limit int) ([]Entry, error)
}

// Entry é uma pergunta com a resposta do agente.
type Entry struct {
	Question  string    `json:"question" firestore:"question"`
	Answer    string    `json:"answer" firestore:"answer"`
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
}

const historyLimit = 20

type askRequest struct {
	Question string `json:"question"`
}

// newApp monta as rotas da API.
func newApp(agent AgentClient, history HistoryStore) *fiber.App {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Post("/ask", func(c fiber.Ctx) error {
		var req askRequest
		if err := c.Bind().JSON(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "corpo inválido, envie {\"question\": \"...\"}"})
		}
		question := strings.TrimSpace(req.Question)
		if question == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "a pergunta não pode ser vazia"})
		}

		answer, err := agent.Ask(c.Context(), question)
		if err != nil {
			log.Printf("erro ao chamar o agente: %v", err)
			msg := "o agente não respondeu, tente novamente"
			var ae *agentError
			if errors.As(err, &ae) && ae.message != "" {
				msg = ae.message
			}
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": msg})
		}

		// O histórico é "melhor esforço": se o Firestore falhar, a resposta ainda volta.
		entry := Entry{Question: question, Answer: answer, CreatedAt: time.Now().UTC()}
		if err := history.Save(c.Context(), entry); err != nil {
			log.Printf("erro ao salvar histórico: %v", err)
		}

		return c.JSON(fiber.Map{"question": question, "answer": answer})
	})

	app.Get("/history", func(c fiber.Ctx) error {
		entries, err := history.List(c.Context(), historyLimit)
		if err != nil {
			log.Printf("erro ao listar histórico: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "não foi possível ler o histórico"})
		}
		if entries == nil {
			entries = []Entry{}
		}
		return c.JSON(entries)
	})

	return app
}
