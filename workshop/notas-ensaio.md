# Notas do ensaio (2026-12-04, projeto terraform-gcp-talk)

Tempos medidos rodando cada passo como no workshop:

| Passo | O que roda | Tempo |
|---|---|---|
| 0 — Preparação | criar bucket do state + `terraform init` | ~10 s (+ download do provider) |
| 1 — Fundação | `apply` (APIs + espera de 60 s + Artifact Registry) | 1 min 48 s |
| 1 — Build | `gcloud builds submit` (API e agente em paralelo) | 5 min 13 s (roda em segundo plano durante o passo 2) |
| 2 — Identidade | `apply` (service accounts + permissões) | 44 s |
| 3 — Agente | `apply` (Cloud Run do agente) | 28 s |
| 4 — Aplicação | `apply` (Firestore + API + permissões do Cloud Run) | 35 s |
| Encerramento | `terraform destroy` | 49 s |

Total de espera somando os applies: ~4 min. O build de ~5 min cabe na explicação do passo 2.

## O que aprendemos

- **Propagação de IAM:** logo depois do apply, a API pode responder
  `"o agente não respondeu, tente novamente"` por 1 a 4 minutos. As permissões
  novas demoram para valer. É só esperar e tentar de novo. No workshop isso quase
  aparece, porque as permissões do agente (passo 2) e a permissão da API para
  chamar o agente (passo 3) são criadas bem antes
  da primeira pergunta.
- **Modelo:** `gemini-2.5-flash` não existe mais na Vertex AI. Usamos
  `gemini-4-hydrogen` (Gemini 4) no endpoint `global`. Ele não existe em
  `us-central1`: o endpoint precisa ser `global`.
- **Segundo apply do zero** (depois do destroy) funcionou sem nenhum passo manual,
  inclusive recriando o Firestore.
- O agente sem token responde **403**: só a API consegue chamá-lo.
- Pergunta vazia na API responde **400**.
- **`$PROJECT_ID` vazio:** a variável só existe na sessão do terminal. Se o
  Cloud Shell reiniciar (ficou ocioso), o bucket vira `gs://-tfstate` e o
  comando falha. Rode de novo o `export PROJECT_ID=$(gcloud config get project)`.

## Roteiro dos slides (50 min)

| Tempo | Slide |
|---|---|
| até 1:00 | Créditos do Google Cloud (QR na tela enquanto a sala entra) |
| 0:20–1:00 | Sobre mim |
| 1:00–4:50 | Problema, Terraform, conceitos, a aplicação, ADK 2.0, "17 recursos" |
| 4:50–5:20 | Antes de começar (conta, créditos, projeto, console aberto) |
| 5:20–5:30 | Citação: vá para o terminal |
| 5:30–7:30 | Configurar o Cloud Shell (`git clone`, `gcloud config set project`, `export PROJECT_ID`, `checar-ambiente.sh`) |
| 7:30–10:00 | Passo 0: state remoto e `terraform init` |
| 10:00–18:00 | Passo 1: APIs e Artifact Registry, build em segundo plano |
| 18:00–26:00 | Passo 2: service accounts e permissões |
| 26:00–35:00 | Passo 3: agente no Cloud Run |
| 35:00–43:00 | Passo 4: Firestore e API pública |
| 43:00–47:00 | Encerramento: `terraform destroy` e bucket do state |
| 47:00–47:45 | Para casa: CI sem chaves |
| 47:45–50:00 | Fechamento e perguntas |
