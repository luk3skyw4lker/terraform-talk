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
