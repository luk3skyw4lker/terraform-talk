# cloudrun_api.tf — a API pública. Ela recebe as perguntas, chama o agente
# e guarda o histórico no Firestore.

resource "google_cloud_run_v2_service" "api" {
  name     = "api"
  location = var.region

  deletion_protection = false

  template {
    service_account = google_service_account.api.email

    containers {
      image = local.api_image

      ports {
        container_port = 8080
      }

      env {
        name  = "GOOGLE_CLOUD_PROJECT"
        value = var.project_id
      }
      env {
        # Uma referência entre recursos: o Terraform cria o agente antes
        # e passa a URL dele para a API.
        name  = "AGENT_URL"
        value = google_cloud_run_v2_service.agent.uri
      }
    }
  }

  depends_on = [
    google_project_iam_member.api_firestore,
    google_firestore_database.default,
  ]
}

# Só a service account da API pode chamar o agente.
resource "google_cloud_run_v2_service_iam_member" "api_calls_agent" {
  name     = google_cloud_run_v2_service.agent.name
  location = var.region
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.api.email}"
}

# Qualquer pessoa na internet pode chamar a API.
resource "google_cloud_run_v2_service_iam_member" "api_public" {
  name     = google_cloud_run_v2_service.api.name
  location = var.region
  role     = "roles/run.invoker"
  member   = "allUsers"
}
