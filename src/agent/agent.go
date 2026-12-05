package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

const appName = "ajudante_cloud"

const instruction = `Você é o "Ajudante Cloud", um agente do workshop "Terraform na Prática".
Responda sempre em português do Brasil, de forma curta (no máximo 5 frases) e didática.
Seu assunto é Google Cloud e Terraform. Se perguntarem onde ou como você está rodando,
use a ferramenta deployment_info e explique o resultado. Para outros assuntos,
recuse com educação e sugira uma pergunta sobre nuvem.`

// newCloudAgent monta o agente ADK: modelo Gemini (via Vertex AI) + ferramentas.
func newCloudAgent(ctx context.Context, project, location, modelName string) (agent.Agent, error) {
	// Backend Vertex AI: autentica com a service account do Cloud Run, sem chave de API.
	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		Backend:  genai.BackendVertexAI,
		Project:  project,
		Location: location,
	})
	if err != nil {
		return nil, fmt.Errorf("criando modelo: %w", err)
	}

	infoTool, err := functiontool.New(functiontool.Config{
		Name:        "deployment_info",
		Description: "Retorna o serviço, a revisão, a região e o projeto onde este agente está rodando.",
	}, deploymentInfo)
	if err != nil {
		return nil, fmt.Errorf("criando ferramenta: %w", err)
	}

	return llmagent.New(llmagent.Config{
		Name:        appName,
		Model:       model,
		Description: "Responde dúvidas sobre Google Cloud e Terraform.",
		Instruction: instruction,
		Tools:       []tool.Tool{infoTool},
	})
}

// adkAnswerer executa o agente com o runner do ADK. Cada pergunta usa uma
// sessão nova em memória (o agente não guarda estado entre chamadas).
type adkAnswerer struct {
	runner   *runner.Runner
	sessions session.Service
}

func newADKAnswerer(a agent.Agent) (*adkAnswerer, error) {
	sessions := session.InMemoryService()
	r, err := runner.New(runner.Config{AppName: appName, Agent: a, SessionService: sessions})
	if err != nil {
		return nil, err
	}
	return &adkAnswerer{runner: r, sessions: sessions}, nil
}

func (a *adkAnswerer) Answer(ctx context.Context, question string) (string, error) {
	const userID = "workshop"
	created, err := a.sessions.Create(ctx, &session.CreateRequest{AppName: appName, UserID: userID, SessionID: uuid.NewString()})
	if err != nil {
		return "", fmt.Errorf("criando sessão: %w", err)
	}
	sessionID := created.Session.ID()
	defer func() {
		_ = a.sessions.Delete(context.WithoutCancel(ctx), &session.DeleteRequest{AppName: appName, UserID: userID, SessionID: sessionID})
	}()

	msg := genai.NewContentFromText(question, genai.RoleUser)
	var sb strings.Builder
	for event, err := range a.runner.Run(ctx, userID, sessionID, msg, agent.RunConfig{}) {
		if err != nil {
			if isQuotaError(err) {
				return "", errQuota
			}
			return "", err
		}
		if event == nil || !event.IsFinalResponse() || event.Content == nil {
			continue
		}
		for _, p := range event.Content.Parts {
			if p.Text != "" && !p.Thought {
				sb.WriteString(p.Text)
			}
		}
	}
	answer := strings.TrimSpace(sb.String())
	if answer == "" {
		return "", fmt.Errorf("o modelo não devolveu texto")
	}
	return answer, nil
}
