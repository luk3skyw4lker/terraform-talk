# cloudrun_agent.tf — o agente de IA roda no Cloud Run.
# Ele NÃO é público: só quem tiver permissão de "invoker" consegue chamar.

resource "google_cloud_run_v2_service" "agent" {
  name     = "agent"
  location = var.region

  deletion_protection = false

  template {
    service_account = google_service_account.agent.email

    containers {
      image = local.agent_image

      ports {
        container_port = 8080
      }

      env {
        name  = "GOOGLE_CLOUD_PROJECT"
        value = var.project_id
      }
      env {
        name  = "GOOGLE_CLOUD_LOCATION"
        value = "global" # endpoint da Vertex AI com os modelos Gemini mais novos
      }
      env {
        name  = "REGION"
        value = var.region
      }
      env {
        name  = "GEMINI_MODEL"
        value = var.gemini_model
      }
    }
  }

  depends_on = [google_project_iam_member.agent_vertex]
}

# Só a service account da API pode chamar o agente.
# Criada já neste passo (a api-sa existe desde o passo 2): permissões novas
# demoram alguns minutos para valer, e assim estão prontas no passo 4.
resource "google_cloud_run_v2_service_iam_member" "api_calls_agent" {
  name     = google_cloud_run_v2_service.agent.name
  location = var.region
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.api.email}"
}
