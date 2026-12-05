# Terraform on GCP Workshop Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the AWS talk repo with a 50-minute follow-along GCP workshop: a Go API and a Go ADK agent on Cloud Run, Firestore, IAM, and Vertex AI, all built with Terraform, plus step branches, a pt-BR guide, and an updated deck.

**Architecture:** `src/api` (Fiber, public) receives `POST /ask`, calls `src/agent` (ADK Go, private) with a Google ID token, and saves Q&A to Firestore. The agent calls Gemini through Vertex AI using its service account. `terraform/` builds everything in a project. The state lives in a GCS bucket created with one gcloud command.

**Tech Stack:** Go 1.25 (go.mod floor), Fiber v3, `google.golang.org/adk` v1.10.0, `google.golang.org/genai`, `cloud.google.com/go/firestore`, `google.golang.org/api/idtoken`, Terraform ≥ 1.9 with `hashicorp/google` ~> 7.0, Cloud Build, Cloud Run v2.

**Spec:** `docs/superpowers/specs/2026-12-04-gcp-adk-workshop-design.md`

## Global Constraints

- Event is 2026-12-05. Priority if time runs short: event listing → code + Terraform + step branches working end to end → prework text → deck copy → guide polish → CI module.
- Everything attendee- or organizer-facing is in Brazilian Portuguese only. Code identifiers stay in English; code comments in pt-BR.
- Region default `us-central1`. Variables: `project_id`, `region`.
- Rehearsal project: `terraform-gcp-talk`. Don't delete it. `google_project_service` uses `disable_on_destroy = false`.
- `terraform destroy` must succeed with no manual steps (`deletion_protection = false` on Cloud Run, `deletion_policy = "DELETE"` on Firestore).
- No API keys. The agent authenticates to Vertex AI as `agent-sa`.
- Gemini model: `gemini-2.5-flash` via env var `GEMINI_MODEL` (verify it's available on Vertex AI in `us-central1` during Task 4; swap the default if not).
- The current AWS version is preserved as git tag `talk-aws` before any file is removed.
- Nothing is pushed to GitHub (branches, tags) without asking the user first.
- Both services listen on `$PORT` (Cloud Run), default `8080`.

## Review Focus

1. Empty or missing `question` in `POST /ask` → 400 with a pt-BR message, never a call to the agent (Task 1 test).
2. Agent unreachable or returns non-200 → api answers 502 with a pt-BR message instead of hanging; 15 s timeout on the agent call (Task 1 test).
3. Gemini quota/429 on new accounts → agent answers 503 with a pt-BR message ("cota do Gemini esgotada…") instead of 500/crash (Task 2 test).
4. Firestore write fails → api still returns the answer and logs the error; history is best-effort (Task 1 test).
5. First `terraform apply` right after enabling APIs → resources fail with "API not enabled". Every resource depends on `google_project_service` and a `time_sleep` of 60 s (verified live in Task 4).

---

### Task 0: Preserve the talk and clean the repo

**Files:**
- Delete: `terraform/*.tf`, `terraform/terraform.tfvars.example`, root `Dockerfile`
- Move: `src/main.go` → `src/api/main.go`

- [ ] **Step 1:** `git tag talk-aws main` (local only).
- [ ] **Step 2:** Remove the AWS files and move the API, then `go build ./...` → succeeds.
- [ ] **Step 3:** Commit `chore: remove AWS infra, move api to src/api`.

### Task 1: API service

**Files:**
- Create: `src/api/handlers.go`, `src/api/agent_client.go`, `src/api/history.go`, `src/api/handlers_test.go`, `src/api/Dockerfile`
- Modify: `src/api/main.go`, `go.mod`

**Interfaces:**
- Produces (HTTP): `GET /` → `{"status":"ok"}`; `POST /ask` body `{"question": string}` → 200 `{"question": string, "answer": string}`; `GET /history` → 200 `[{"question","answer","createdAt"}]`, newest first, max 20.
- Produces (env): `AGENT_URL` (required), `GOOGLE_CLOUD_PROJECT` (required for Firestore), `PORT`.
- Consumes: agent `POST {AGENT_URL}/ask` body `{"question"}` → `{"answer"}` (Task 2).
- Go types (package `main`):
  - `type AgentClient interface { Ask(ctx context.Context, question string) (string, error) }`; real impl `httpAgentClient` uses `idtoken.NewClient(ctx, agentURL)` with a 15 s timeout.
  - `type HistoryStore interface { Save(ctx context.Context, e Entry) error; List(ctx context.Context, limit int) ([]Entry, error) }`; `type Entry struct { Question, Answer string; CreatedAt time.Time }` (JSON camelCase); real impl `firestoreHistory`, collection `perguntas`.
  - `func newApp(agent AgentClient, history HistoryStore) *fiber.App`

- [ ] **Step 1: Write failing tests** in `handlers_test.go` using `app.Test(httptest.NewRequest(...))` with fakes:
  - `TestAskReturnsAnswer`: fake agent returns `"olá"` → 200, body `answer == "olá"`, fake store got 1 entry.
  - `TestAskRejectsEmptyQuestion`: body `{"question":"  "}` → 400, `error == "a pergunta não pode ser vazia"`, agent not called.
  - `TestAskAgentFailure`: fake agent returns error → 502, `error == "o agente não respondeu, tente novamente"`.
  - `TestAskHistoryFailureStillAnswers`: store `Save` errors → still 200 with answer.
  - `TestHistoryLists`: store returns 2 entries → 200, array length 2.
- [ ] **Step 2:** `go test ./src/api/...` → FAIL (undefined `newApp`).
- [ ] **Step 3:** Implement the handlers, clients and `main.go` wiring (fails fast if `AGENT_URL` is missing). Comments in pt-BR.
- [ ] **Step 4:** `go test ./src/api/...` → PASS. `go vet ./...` → clean.
- [ ] **Step 5:** `src/api/Dockerfile`: multi-stage from the old root Dockerfile, build context = repo root, `go build -o /app ./src/api`, `EXPOSE 8080`. `docker build -f src/api/Dockerfile -t api .` → succeeds.
- [ ] **Step 6:** Commit `feat(api): ask and history endpoints calling the agent`.

### Task 2: ADK agent service

**Files:**
- Create: `src/agent/main.go`, `src/agent/agent.go`, `src/agent/tools.go`, `src/agent/server.go`, `src/agent/server_test.go`, `src/agent/tools_test.go`, `src/agent/Dockerfile`

**Interfaces:**
- Produces (HTTP): `POST /ask` `{"question"}` → 200 `{"answer"}`; 400 on empty; 503 `{"error":"cota do Gemini esgotada no seu projeto, tente de novo em instantes"}` on quota/429; 500 `{"error":"erro ao gerar resposta"}` otherwise. `GET /` → `{"status":"ok"}`.
- Produces (env): `GOOGLE_CLOUD_PROJECT`, `GOOGLE_CLOUD_LOCATION` (= region), `GEMINI_MODEL`, `K_SERVICE`/`K_REVISION` (set by Cloud Run, read by the tool), `PORT`.
- Go types:
  - `type Answerer interface { Answer(ctx context.Context, question string) (string, error) }`; real impl `adkAnswerer` wraps `runner.Runner` with `session.InMemoryService()`, a new session id per request, and concatenates the text parts of the final events.
  - `var errQuota = errors.New("quota")`: `adkAnswerer` maps genai 429 / `RESOURCE_EXHAUSTED` to it.
  - `func newServer(a Answerer) http.Handler` (stdlib `net/http`; no Fiber needed here).
  - Tool `deployment_info` via `functiontool.New`, args `struct{}`, result `DeploymentInfo{Service, Revision, Region, Project string}` read from env; `func deploymentInfo(tool.Context, struct{}) (DeploymentInfo, error)`.
- Agent: `llmagent.New` with Name `ajudante_cloud`, model from `gemini.NewModel(ctx, os.Getenv("GEMINI_MODEL"), &genai.ClientConfig{Backend: genai.BackendVertexAI, Project: ..., Location: ...})`. pt-BR instruction: answers questions about Google Cloud and Terraform briefly (≤ 5 sentences), in Brazilian Portuguese, uses `deployment_info` when asked where/how it's running, and politely declines other topics.

- [ ] **Step 1: Write failing tests:**
  - `TestAskOK`: fake answerer returns `"Cloud Run é…"` → 200, `answer` matches.
  - `TestAskEmpty`: → 400.
  - `TestAskQuota`: fake returns `errQuota` → 503 with the exact quota message above.
  - `TestAskOtherError` → 500.
  - `TestDeploymentInfoReadsEnv`: `t.Setenv("K_SERVICE","agent")` etc. → fields match.
- [ ] **Step 2:** `go test ./src/agent/...` → FAIL.
- [ ] **Step 3:** Implement. Check the `adk@v1.10.0` `examples/rest` and `examples/vertexai` for runner/session usage.
- [ ] **Step 4:** `go test ./...` → PASS; `go vet ./...` clean.
- [ ] **Step 5:** Local smoke: `GOOGLE_CLOUD_PROJECT=terraform-gcp-talk GOOGLE_CLOUD_LOCATION=us-central1 GEMINI_MODEL=gemini-2.5-flash go run ./src/agent` then `curl -XPOST localhost:8080/ask -d '{"question":"O que é Cloud Run?"}'` → a pt-BR answer. Requires `aiplatform.googleapis.com` enabled; enable it with gcloud for this smoke only, since Terraform will manage it later.
- [ ] **Step 6:** `src/agent/Dockerfile` (same pattern as api). `docker build -f src/agent/Dockerfile .` → succeeds.
- [ ] **Step 7:** Commit `feat(agent): ADK Go cloud helper agent on Vertex AI`.

### Task 3: Terraform

**Files (all in `terraform/`):** `versions.tf`, `variables.tf`, `terraform.tfvars.example`, `apis.tf`, `registry.tf`, `iam.tf`, `firestore.tf`, `cloudrun.tf`, `outputs.tf`, `cloudbuild.yaml` (repo root, builds both images)

**Interfaces:**
- Variables: `project_id` (string, no default), `region` (default `us-central1`), `gemini_model` (default `gemini-2.5-flash`), `image_tag` (default `latest`).
- Locals: `registry = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.app.repository_id}"`; images `${local.registry}/api:${var.image_tag}`, `.../agent:${var.image_tag}`.
- Resource names (used by guide and step branches): `google_project_service.apis` (for_each over run, artifactregistry, cloudbuild, aiplatform, firestore, iam), `time_sleep.apis_ready` (60 s), `google_artifact_registry_repository.app` (id `workshop`), `google_service_account.api` (`api-sa`), `google_service_account.agent` (`agent-sa`), `google_project_iam_member.agent_vertex` (`roles/aiplatform.user`), `google_project_iam_member.api_firestore` (`roles/datastore.user`), `google_cloud_run_v2_service_iam_member.api_calls_agent` (`roles/run.invoker`), `google_cloud_run_v2_service_iam_member.api_public` (`allUsers`), `google_firestore_database.default` (`(default)`, `FIRESTORE_NATIVE`, location = `var.region`... use `nam5` if the region isn't supported), `google_cloud_run_v2_service.agent` / `.api`.
- Outputs: `api_url`, `agent_url`, `registry_url`.
- Backend: `backend "gcs" { prefix = "workshop" }`, bucket passed via `-backend-config`.
- `cloudbuild.yaml`: builds and pushes `api` and `agent` with `_REGION`, `_REPO` substitutions, tag `latest`. Command: `gcloud builds submit --config cloudbuild.yaml --substitutions=_REGION=us-central1,_REPO=workshop .`

- [ ] **Step 1:** Write the files. Each file has a short pt-BR comment block at the top explaining what it teaches (the guide quotes them).
- [ ] **Step 2:** `terraform -chdir=terraform init -backend=false && terraform -chdir=terraform validate` → "Success!". `terraform fmt -check -recursive terraform` → no output.
- [ ] **Step 3:** Commit `feat(terraform): GCP infra for api, agent, firestore, IAM`.

### Task 4: Live rehearsal on `terraform-gcp-talk` (time it)

- [ ] **Step 1:** Time each phase with `time`. `gcloud config set project terraform-gcp-talk`; `gcloud storage buckets create gs://terraform-gcp-talk-tfstate --location=us-central1`; `terraform init -backend-config="bucket=terraform-gcp-talk-tfstate"`.
- [ ] **Step 2:** Apply in step order using `-target` sets that match the step branches (APIs+registry → Cloud Build → IAM → agent → firestore+api). Record minutes per phase.
- [ ] **Step 3:** Verify: `curl $(terraform output -raw api_url)/ask -XPOST -H 'content-type: application/json' -d '{"question":"Onde você está rodando?"}'` → a pt-BR answer mentioning Cloud Run/the region; `/history` → 1 entry; `curl $(terraform output -raw agent_url)/ask` without a token → 403.
- [ ] **Step 4:** Fix whatever broke (fold fixes into Tasks 1–3 files), re-run apply until clean.
- [ ] **Step 5:** `terraform destroy` → succeeds without manual steps. Then re-apply once more from scratch to confirm a second run works (Firestore re-create edge case). Keep the second deployment up as the speaker's fallback demo URL; tell the user to destroy it after the event.
- [ ] **Step 6:** Write the timings in `workshop/notas-ensaio.md`. If total live time for steps 1–4 is > 33 min, cut `/history` + Firestore per the spec.
- [ ] **Step 7:** Commit `fix: rehearsal fixes` (if any) + notes.

### Task 5: Step branches

**Files:** Create `workshop/build-steps.sh`

- [ ] **Step 1:** The script creates `step-0`…`step-4` from the current branch. Each branch has the full `src/` and `cloudbuild.yaml`, plus the Terraform files up to that step:
  - step-0: `versions.tf`, `variables.tf`, `terraform.tfvars.example`
  - step-1: + `apis.tf`, `registry.tf`, `outputs.tf` (registry_url only)
  - step-2: + `iam.tf` without the Cloud Run IAM members
  - step-3: + `cloudrun.tf` agent service, `api_calls_agent` is not yet in it; outputs + agent_url
  - step-4: everything (= final)
  Each branch is one commit on top of the previous one. Re-running the script force-recreates the local branches.
- [ ] **Step 2:** For each branch: `git checkout step-N && terraform -chdir=terraform validate` → Success.
- [ ] **Step 3:** Commit the script. **Ask the user before pushing** the branches and the `talk-aws` tag.

### Task 6: Prework + organizer text + guide (pt-BR)

**Files:** `README.md` (rewrite), `workshop/README.md`, `workshop/00-preparacao.md`, `workshop/01-fundacao.md` … `workshop/04-aplicacao.md`, `workshop/05-encerramento.md`, `workshop/checar-ambiente.sh`

- [ ] **Step 1:** `workshop/README.md`: the event listing exactly as in the spec, the agenda table, links to the steps.
- [ ] **Step 2:** `00-preparacao.md` (prework, the part to send tonight): personal Gmail, enable billing/free trial, create a project, open Cloud Shell, run `checar-ambiente.sh`. The script checks `gcloud config get project` is set, billing is enabled (`gcloud billing projects describe`), and terraform is present; prints ✅/❌ lines in pt-BR. `bash -n` passes; run it against `terraform-gcp-talk` → all ✅.
- [ ] **Step 3:** Step files 01–04: goal, `git checkout step-N`, the commands, what each new resource does, a "⏸️ Pausa" box with 2–3 things to note or type, how to check it worked, and how to catch up. Use the rehearsal's real outputs and timings. 04 includes the org-policy fallback (`gcloud run services proxy api --region us-central1`) and the quota note.
- [ ] **Step 4:** `05-encerramento.md`: `terraform destroy`, delete the state bucket, optionally delete the project, next steps (CI module).
- [ ] **Step 5:** Root `README.md`: short pt-BR summary pointing to `workshop/`, mentioning the tag `talk-aws` for the original talk.
- [ ] **Step 6:** Commit `docs: workshop guide in pt-BR`.

### Task 7: Deck copy

- [ ] **Step 1:** Copy deck `1Fx4hgvUKUSfiX1ANDEdlembkkjiJi8XMjjqle46vM38` with the Drive connector as "Workshop: Terraform na Prática no Google Cloud". Load the `anthropic-skills:google-workspace` skill first.
- [ ] **Step 2:** Edit the copy per the spec's "Deck changes": update Conceitos Essenciais (Cloud Run, Artifact Registry, Firestore; State local ou GCS); add the architecture, "O que é ADK", prework, one slide per step with commands + "⏸️ Pausa", custo/destroy, CI take-home slides; the repo link on the thanks slide. Match the existing layouts by duplicating existing slides.
- [ ] **Step 3:** Verify with slide thumbnails that the text fits and nothing overflows.
- [ ] **Fallback:** if the copy or edits are refused, write `workshop/slides.md` with the slide texts in order.

### Task 8: CI take-home module

**Files:** `terraform/ci.tf`, `.github/workflows/deploy.yml`, `workshop/06-ci-para-casa.md`

- [ ] **Step 1:** `ci.tf` behind `var.enable_ci` (default false) and `var.github_repo` (`"owner/repo"`): WIF pool `github`, OIDC provider with `attribute_condition = "assertion.repository == '${var.github_repo}'"`, `ci-sa` with the roles needed to apply (`roles/editor` + `roles/resourcemanager.projectIamAdmin` + `roles/run.admin`; documented as a workshop simplification), `roles/iam.workloadIdentityUser` binding. Outputs `ci_provider`, `ci_service_account` (null when disabled).
- [ ] **Step 2:** `deploy.yml`: runs only if `vars.GCP_PROJECT_ID != ''`; `actions/checkout@v4`, `google-github-actions/auth@v2` with WIF, `setup-gcloud`, `hashicorp/setup-terraform@v3`, `gcloud builds submit`, then `terraform init -backend-config=bucket=${{ vars.TF_STATE_BUCKET }}` and `apply -auto-approve -var project_id=... -var image_tag=${{ github.sha }}` in `terraform/`. The image tag is the sha, so Cloud Run picks up new revisions.
- [ ] **Step 3:** `terraform validate` with `enable_ci=true` → Success. `actionlint` if available, otherwise check the YAML parses.
- [ ] **Step 4:** Guide file in pt-BR; commit `feat: keyless CI take-home module`.

### Task 9: Final check

- [ ] `go test ./...`, `terraform validate` on main and each step branch, `bash -n workshop/*.sh`.
- [ ] Grep attendee-facing files for English leftovers.
- [ ] Report to the user: the fallback demo URL, the deck copy link, the reminders to push (after asking) and to destroy after the event.
