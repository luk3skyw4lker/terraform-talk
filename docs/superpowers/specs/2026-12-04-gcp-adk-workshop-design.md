# Design: Terraform on GCP Workshop (with an ADK agent)

Date: 2026-12-04
Status: draft, awaiting approval

## Intent

Turn the talk "Terraform na Prática: Criando Infraestrutura como Código"
(AWS, live demo by the speaker) into a **50-minute hands-on workshop on GCP**.
Attendees know basic programming. By the end, each one has built, in their
**own GCP account**, the full infrastructure for a real application with AI
integration, from an empty project to a working public URL, using only
Terraform. Then they tear it down. They should understand *why* each piece
exists, not just have run commands.

## Goals

- Every attendee ends with a live URL that answers questions using a Gemini-backed
  ADK agent, deployed by their own `terraform apply`.
- They see and understand the core Terraform ideas from the original deck
  (provider, resource, state, plan, apply), now with GCP terms, plus remote state
  in GCS, dependencies between resources, variables and outputs.
- They understand the architecture of an AI app on GCP: container registry,
  two services, service accounts with least privilege, a database, and model
  access through Vertex AI.
- They leave with a repo they can redo alone at home (self-paced guide).

## Non-goals

- Teaching Go or ADK in depth. The agent code is shown briefly, not written live.
- VPCs, VMs, load balancers, custom domains (the old AWS EC2/VPC content is
  dropped; may come back later as an optional extra module).
- Multiple environments, modules authoring, workspaces.
- Live CI setup. CI with keyless auth is *shown* and left as a take-home module.

## Anti-goals (failure even if it technically works)

- Attendees stuck on account or setup issues for the first 15 minutes.
- Someone gets a surprise bill because nothing told them to destroy.
- The flow depends on local installs (Terraform, Docker, Go) on attendees' laptops.
- People only watch and press Enter, with no time to take notes or type parts
  themselves.

## Constraints

- **The event is tomorrow, 2026-12-05.** Build today, rehearse once end to end
  on `terraform-gcp-talk` tonight. Priority order if time runs short:
  (1) the event listing, sent to organizers right away; (2) app code + Terraform
  + step branches, working end to end; (3) prework text attendees can get
  tonight; (4) deck copy; (5) self-paced guide polish; (6) CI take-home module.
  Cut `/history` + Firestore first if the rehearsal shows the timing is too long.
- Headcount unknown. Brand-new accounts may hit low Gemini quotas, so as cheap
  insurance the agent falls back to a clear pt-BR error message instead of
  crashing, and the speaker's own deployed URL can serve as the shared fallback
  demo. *Claude's call.*
- 50 minutes total, including intro and Q&A.
- Attendees use their own GCP accounts → billing must be enabled before the day
  (free trial is fine). Vertex AI needs billing.
- The deck is in Portuguese (pt-BR) and the audience is Portuguese-speaking.
- The existing repo is Go (Fiber v3) and should stay Go.
- **Everything attendee- or organizer-facing is in Brazilian Portuguese only**:
  deck, self-paced guide, prework, README, event listing, agent responses.
  No English versions. (Decided by the user.) Code identifiers stay in English
  as usual; code comments in pt-BR.

## Approaches considered

1. **Prep work + fill-in-the-blanks.** Attendees write key resources at
   checkpoints, boilerplate provided. Most learning by doing, highest risk of
   people falling behind in 50 minutes.
2. **Follow-along, everything pre-written** — **chosen.** Attendees apply step by
   step while the speaker explains each file. Most reliable. The speaker adds
   pauses after each step so people can take notes or type parts of the infra
   themselves, which addresses the "only watching" weakness.
3. **Smaller app, fully from scratch.** One Cloud Run service with the agent,
   every line typed. Real authorship but loses the multi-service and IAM parts
   that make it a "full application."

Chosen: **2**, with deliberate pause moments after each step.

## Decided by the user

- Audience: basic programming knowledge.
- Outcome: full understanding of how to create the infra for a complete app with
  AI integration, from scratch, with Terraform.
- Everything on GCP. Include an ADK piece.
- 50 minutes. Attendees use their own GCP accounts.
- Format: follow-along with pre-written code, speaker pauses for notes/typing.

## The application (proposed by Claude, accepted in conversation)

```
 user ──HTTP──▶ api (Cloud Run, public)
                 │  POST /ask {question}
                 │  saves Q&A to Firestore, GET /history lists them
                 │
                 └──HTTP + ID token──▶ agent (Cloud Run, private, ADK Go)
                                         └──▶ Gemini via Vertex AI
```

- **api**: the current Fiber app, moved to `src/api/`. Keeps `GET /`, adds
  `POST /ask` (forwards to agent, stores result) and `GET /history`. Reads the
  agent URL from an env var and calls it with a Google-signed ID token
  (service-to-service auth).
- **agent**: new, `src/agent/`, built with ADK for Go. Exposes an HTTP endpoint,
  uses a Gemini model through Vertex AI (authenticates as its service account, so
  **no API keys**; Secret Manager, mentioned earlier in the chat, is dropped for
  that reason). Has at least one function tool so the ADK concept of "agent +
  tools" is visible. *Claude's call:* the agent's topic and tool are left to the
  builder; something light and related to the workshop is preferred (e.g. a
  "cloud helper" that answers questions about GCP/Terraform and has a tool that
  returns the current deployment info from env vars).
- Agent sessions are in-memory (stateless per request). Persistence lives in the
  api via Firestore, so the database teaches an IAM grant without coupling to ADK
  session internals. *Claude's call.*

## Infrastructure (Terraform, `terraform/`, replaces the AWS files)

| File | Contents | Teaches |
|---|---|---|
| `versions.tf` | `google` provider, required versions, `backend "gcs" {}` (partial config) | provider, remote state |
| `variables.tf` / `terraform.tfvars.example` | `project_id`, `region` (default `us-central1`) | variables |
| `apis.tf` | `google_project_service` for run, artifactregistry, cloudbuild, aiplatform, firestore, iam | enabling APIs, `depends_on` |
| `registry.tf` | `google_artifact_registry_repository` (docker) | registry |
| `iam.tf` | `api-sa`, `agent-sa`; `agent-sa` → `roles/aiplatform.user`; `api-sa` → `roles/datastore.user`; `api-sa` → `run.invoker` on the agent service only; `allUsers` → invoker on api | least privilege |
| `firestore.tf` | `google_firestore_database` `(default)`, native mode, `deletion_policy = "DELETE"` | managed database |
| `cloudrun.tf` | two `google_cloud_run_v2_service`, `deletion_protection = false`, agent URL passed as env to api | services, references between resources |
| `outputs.tf` | `api_url`, `agent_url`, `registry_url` | outputs |
| `ci.tf` (take-home) | Workload Identity Pool + provider for GitHub, CI service account; off by default (`enable_ci = false`) | keyless CI |

Images: Terraform creates the Artifact Registry repo, then the attendees run
`gcloud builds submit` for both images (Cloud Build, so no Docker locally). The
build is started right after step 1 and runs in the background while the speaker
explains IAM.

State: the GCS bucket is created with one `gcloud storage buckets create` command
in setup (chicken-and-egg explained in one sentence), then
`terraform init -backend-config="bucket=..."`.

Everything must survive a clean `terraform destroy` with no manual steps.

## Repo layout and checkpoints

```
src/api/        Fiber API + Dockerfile
src/agent/      ADK Go agent + Dockerfile
terraform/      as above
workshop/       self-paced guide (pt-BR), one file per step + prework
.github/workflows/deploy.yml   fixed: runs in terraform/, WIF auth, GCS state
```

Git branches `step-0` … `step-4`, each a complete, applyable state. Anyone who
falls behind runs `git checkout step-N && terraform apply`. `main` = final state.

## Workshop flow (50 min)

| Time | Step | What happens | Pause |
|---|---|---|---|
| 0–5 | Intro | Cut-down deck: problem, IaC, Terraform concepts (GCP terms), architecture slide | — |
| 5–10 | step-0 Setup | Cloud Shell, clone, set project, create state bucket, `terraform init` | short |
| 10–18 | step-1 Foundation | provider, variables, APIs, Artifact Registry → apply → start Cloud Build | yes |
| 18–26 | step-2 Identity | service accounts and role grants, least privilege explained | yes |
| 26–35 | step-3 Agent | brief look at ADK code, agent Cloud Run service, Vertex AI access | yes |
| 35–43 | step-4 App | Firestore, api service, public URL, `curl /ask` and `/history` | yes |
| 43–47 | Wrap | `terraform destroy` live, CI/WIF tour (take-home) | — |
| 47–50 | Q&A | | |

## Prework (sent before the day, in pt-BR)

- GCP account with billing enabled (free trial OK), a new project created.
- Open Cloud Shell once (it has Terraform, gcloud, git).
- Optional: one-command check script in the repo that verifies billing and
  project access.

## Where things live

- **Repo:** `github.com/luk3skyw4lker/terraform-talk`, public, existing git
  history kept. Work happens on branch `workshop/gcp-adk`. Before replacing the
  AWS files, tag the current `main` as `talk-aws` so the original talk stays
  available. *Claude's call.* Step branches (`step-0`…`step-4`) are built forward
  from the final state by a script in the repo (`workshop/build-steps.sh`), so
  they can be rebuilt whenever `main` changes.
- **Deck:** Google Slides in the speaker's Drive, "Terraform na Prática: Criando
  Infraestrutura como Código", id `1Fx4hgvUKUSfiX1ANDEdlembkkjiJi8XMjjqle46vM38`.
  Make a copy with the Drive connector and edit the copy with the Slides
  connector. If editing is refused, write the slide content as Markdown in
  `workshop/slides.md` for the speaker to apply by hand.
- **CI target:** the workflow is a take-home module for attendees' forks.
  Project id, WIF provider and state bucket come from GitHub repo variables each
  person fills in. The workflow only runs when those are set (no failing runs on
  the upstream repo). *Claude's call.*
- **Accounts:** the prework tells attendees to use a **personal Gmail** account,
  because company or university org policies can block the public `allUsers`
  grant or restrict regions. Fallback in the guide: keep the api private and test
  it through `gcloud run services proxy`. *Claude's call.*

- **Testing:** the builder tests on the speaker's own GCP account from their Mac
  (gcloud installed and logged in; Terraform 1.14, Go 1.26, Docker available).
  Use the existing project **`terraform-gcp-talk`** ("Terraform GCP Talk"),
  chosen by the speaker. Billing is enabled. As of 2026-12-04, none of the
  workshop APIs (run, artifactregistry, cloudbuild, aiplatform, firestore) are
  enabled, there are no buckets and no Firestore database, so it is close to a
  fresh project. Don't delete the project. Clean up with `terraform destroy`,
  plus deleting the state bucket at the end. Note that `terraform destroy` does
  not disable APIs; set `disable_on_destroy = false` on `google_project_service`
  so the destroy doesn't fight other things in the project.

## Deck changes (pt-BR, on a copy; original untouched — *Claude's call*)

- Keep: title, about me, "Como você criaria…", problem, IaC, fundamentals.
- Update "Conceitos Essenciais": Resource → Cloud Run, Artifact Registry,
  Firestore; State → local ou GCS.
- Add: architecture diagram, "O que é ADK" slide, one slide per step with the
  commands and a visible "pausa" cue, cost/destroy slide, CI take-home slide,
  repo link/QR on the thanks slide. Prework slide/link for sending ahead.
- Replace "Talk is cheap" demo handoff with the step slides (keep the quote as a
  transition if it fits).

## Event listing (for organizers)

A title and short description for the event organizers, written in pt-BR only
(no English version), listing the prerequisites attendees must handle beforehand
(laptop, GCP account with billing on). Kept in `workshop/README.md`. Draft:

> **Terraform na Prática: do zero a uma aplicação com IA no Google Cloud**
>
> Neste workshop mão na massa, você vai construir, na sua própria conta do Google
> Cloud, toda a infraestrutura de uma aplicação com inteligência artificial,
> usando só Terraform. Partindo de um projeto vazio, vamos criar juntos o
> registro de containers, os serviços no Cloud Run, as permissões com o mínimo de
> acesso necessário, o banco de dados Firestore e um agente de IA feito com o
> Agent Development Kit (ADK) do Google, conectado ao Gemini pela Vertex AI. No
> final, você sai com uma URL pública funcionando, entendendo o papel de cada
> peça, e com um repositório para refazer tudo em casa.
>
> **Pré-requisitos:** noções básicas de programação; notebook com navegador;
> conta Google pessoal (Gmail) com o Google Cloud ativado e faturamento
> habilitado (o teste gratuito serve). Não é preciso instalar nada: tudo roda no
> Cloud Shell.

## Cost and safety

Everything fits in free tiers or costs cents (Cloud Run, Firestore, Cloud Build
free minutes, a handful of Gemini calls). The deck and guide end with
`terraform destroy`, and the guide repeats it with a "delete the project" option.

## Left to the builder

- Exact Gemini model version (use the current recommended Flash model on Vertex AI).
- Current ADK Go API surface and how to serve it over HTTP.
- Agent persona/tool details within the guidance above.
- Handling API-enable propagation delays (e.g. `depends_on`, `time_sleep`).
- Timing rehearsal on a brand-new project to check the 50-minute budget, cutting
  `/history` + Firestore first if it runs long.
