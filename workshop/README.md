# Terraform na Prática: do zero a uma aplicação com IA no Google Cloud

Neste workshop mão na massa, você vai construir, na sua própria conta do Google
Cloud, toda a infraestrutura de uma aplicação com inteligência artificial,
usando só Terraform. Partindo de um projeto vazio, vamos criar juntos o
registro de containers, os serviços no Cloud Run, as permissões com o mínimo de
acesso necessário, o banco de dados Firestore e um agente de IA feito com o
Agent Development Kit (ADK 2.0) do Google, conectado ao Gemini pela Vertex AI. No
final, você sai com uma URL pública funcionando, entendendo o papel de cada
peça, e com um repositório para refazer tudo em casa.

**Pré-requisitos:** noções básicas de programação; notebook com navegador;
conta Google pessoal (Gmail) com o Google Cloud ativado e faturamento
habilitado (o teste gratuito serve). Não é preciso instalar nada: tudo roda no
Cloud Shell.

## O que vamos construir

```
 você ──HTTP──▶ api (Cloud Run, pública)
                 │  POST /ask {"question": "..."}
                 │  guarda perguntas e respostas no Firestore (GET /history)
                 │
                 └──HTTP + token──▶ agent (Cloud Run, privado, ADK 2.0 em Go)
                                       └──▶ Gemini pela Vertex AI
```

## Agenda (50 minutos)

| Tempo | Passo | Guia |
|---|---|---|
| 0–5 | Por que infraestrutura como código | slides |
| 5–10 | Preparação: Cloud Shell, state remoto, `terraform init` | [00-preparacao.md](00-preparacao.md) |
| 10–18 | Fundação: APIs, Artifact Registry e build das imagens | [01-fundacao.md](01-fundacao.md) |
| 18–26 | Identidade: service accounts e permissões | [02-identidade.md](02-identidade.md) |
| 26–35 | O agente de IA no Cloud Run | [03-agente.md](03-agente.md) |
| 35–43 | Firestore e a API pública | [04-aplicacao.md](04-aplicacao.md) |
| 43–47 | `terraform destroy` e próximos passos | [05-encerramento.md](05-encerramento.md) |
| 47–50 | Perguntas | |

Para casa: [06-ci-para-casa.md](06-ci-para-casa.md), deploy automático pelo
GitHub Actions sem chaves.

## Ficou para trás?

Cada passo tem uma branch com o código pronto até ali:

```bash
git stash                  # guarda o que você digitou, se tiver mexido em algo
git checkout step-3        # por exemplo
cd terraform && terraform apply
```
