# apis.tf — num projeto novo, quase todos os serviços vêm desligados.
# Ligar as APIs também é infraestrutura, então também vira código.

locals {
  apis = [
    "run.googleapis.com",              # Cloud Run
    "artifactregistry.googleapis.com", # registro de imagens
    "cloudbuild.googleapis.com",       # build das imagens na nuvem
    "aiplatform.googleapis.com",       # Vertex AI (Gemini)
    "firestore.googleapis.com",        # banco de dados
    "iam.googleapis.com",              # service accounts
  ]
}

resource "google_project_service" "apis" {
  for_each = toset(local.apis)

  service = each.value

  # Não desliga as APIs no destroy: outras coisas do projeto podem usá-las.
  disable_on_destroy = false
}

# Uma API recém-ligada demora um pouco para responder em todo lugar.
# Esperamos 60 segundos antes de criar recursos que dependem delas.
resource "time_sleep" "apis_ready" {
  depends_on      = [google_project_service.apis]
  create_duration = "60s"
}
