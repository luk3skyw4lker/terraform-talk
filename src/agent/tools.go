package main

import (
	"os"

	"google.golang.org/adk/agent"
)

// DeploymentInfo descreve onde o agente está rodando.
type DeploymentInfo struct {
	Service  string `json:"service"`
	Revision string `json:"revision"`
	Region   string `json:"region"`
	Project  string `json:"project"`
}

// deploymentInfo é a ferramenta (tool) que o agente pode chamar quando alguém
// pergunta onde ou como ele está rodando. O Cloud Run preenche K_SERVICE e
// K_REVISION; o Terraform preenche região e projeto.
func deploymentInfo(_ agent.ToolContext, _ struct{}) (DeploymentInfo, error) {
	service := os.Getenv("K_SERVICE")
	if service == "" {
		service = "local (fora do Cloud Run)"
	}
	return DeploymentInfo{
		Service:  service,
		Revision: os.Getenv("K_REVISION"),
		Region:   os.Getenv("GOOGLE_CLOUD_LOCATION"),
		Project:  os.Getenv("GOOGLE_CLOUD_PROJECT"),
	}, nil
}
