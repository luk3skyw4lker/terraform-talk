# registry.tf — o Artifact Registry guarda as imagens dos nossos containers.
# O Cloud Build vai empurrar as imagens da API e do agente para cá.

resource "google_artifact_registry_repository" "app" {
  repository_id = "workshop"
  location      = var.region
  format        = "DOCKER"
  description   = "Imagens do workshop Terraform na Prática"

  depends_on = [time_sleep.apis_ready]
}

locals {
  registry    = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.app.repository_id}"
  api_image   = "${local.registry}/api:${var.image_tag}"
  agent_image = "${local.registry}/agent:${var.image_tag}"
}
