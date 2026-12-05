# iam.tf — cada serviço tem a sua própria identidade (service account)
# e recebe só as permissões de que precisa. Isso é "menor privilégio".

resource "google_service_account" "api" {
  account_id   = "api-sa"
  display_name = "Service account da API"
  depends_on   = [time_sleep.apis_ready]
}

resource "google_service_account" "agent" {
  account_id   = "agent-sa"
  display_name = "Service account do agente de IA"
  depends_on   = [time_sleep.apis_ready]
}

# O agente pode chamar os modelos do Gemini na Vertex AI.
resource "google_project_iam_member" "agent_vertex" {
  project = var.project_id
  role    = "roles/aiplatform.user"
  member  = "serviceAccount:${google_service_account.agent.email}"
}

# A API pode ler e gravar no Firestore.
resource "google_project_iam_member" "api_firestore" {
  project = var.project_id
  role    = "roles/datastore.user"
  member  = "serviceAccount:${google_service_account.api.email}"
}
