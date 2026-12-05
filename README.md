# Terraform na Prática: do zero a uma aplicação com IA no Google Cloud

Repositório do workshop. Em 50 minutos, cada participante cria no próprio
projeto do Google Cloud toda a infraestrutura de uma aplicação com IA usando
Terraform: Artifact Registry, Cloud Run, service accounts, Firestore e um agente
feito com o ADK 2.0 (Agent Development Kit) usando o Gemini pela Vertex AI.

👉 **Comece pelo guia: [workshop/README.md](workshop/README.md)**

## Estrutura

```
src/api/        API pública em Go (Fiber)
src/agent/      agente de IA em Go (ADK 2.0 + Gemini na Vertex AI)
terraform/      toda a infraestrutura no Google Cloud
cloudbuild.yaml build das imagens no Cloud Build
workshop/       guia passo a passo
```

Branches `step-0` a `step-4`: o código pronto até cada passo do workshop.

## Rodando os testes

```bash
go test ./...
```

## A palestra original (AWS)

A versão anterior, com Terraform na AWS (EC2, VPC e ECR), está na tag
[`talk-aws`](https://github.com/luk3skyw4lker/terraform-talk/tree/talk-aws).
