# ci.tf — módulo "para casa": deploy pelo GitHub Actions sem nenhuma chave.
# Fica desligado por padrão. Para ativar, no terraform.tfvars:
#   enable_ci   = true
#   github_repo = "seu-usuario/seu-fork"
# O passo a passo está em workshop/06-ci-para-casa.md.

variable "enable_ci" {
  description = "Cria a identidade para o GitHub Actions fazer deploy"
  type        = bool
  default     = false
}

variable "github_repo" {
  description = "Repositório que pode fazer deploy, no formato dono/repo"
  type        = string
  default     = ""

  validation {
    condition     = var.github_repo == "" || can(regex("^[^/]+/[^/]+$", var.github_repo))
    error_message = "Use o formato dono/repo, por exemplo luk3skyw4lker/terraform-talk."
  }
}

locals {
  ci      = var.enable_ci ? 1 : 0
  ci_apis = var.enable_ci ? toset(["iamcredentials.googleapis.com", "sts.googleapis.com"]) : toset([])
  ci_roles = var.enable_ci ? toset([
    # Simplificação do workshop: papéis amplos para o CI aplicar tudo.
    # Num projeto real, troque por papéis específicos de cada recurso.
    "roles/editor",
    "roles/resourcemanager.projectIamAdmin",
    "roles/run.admin",
  ]) : toset([])
}

# APIs que a troca de token OIDC por credencial do Google usa.
resource "google_project_service" "ci" {
  for_each = local.ci_apis

  service            = each.value
  disable_on_destroy = false
}

# O "pool" agrupa identidades de fora do Google Cloud.
resource "google_iam_workload_identity_pool" "github" {
  count = local.ci

  workload_identity_pool_id = "github"
  display_name              = "GitHub Actions"

  depends_on = [google_project_service.ci]
}

# O provider confia nos tokens OIDC do GitHub, mas só do seu repositório.
resource "google_iam_workload_identity_pool_provider" "github" {
  count = local.ci

  workload_identity_pool_id          = google_iam_workload_identity_pool.github[0].workload_identity_pool_id
  workload_identity_pool_provider_id = "github-oidc"

  attribute_mapping = {
    "google.subject"       = "assertion.sub"
    "attribute.repository" = "assertion.repository"
  }
  attribute_condition = "assertion.repository == '${var.github_repo}'"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }

  lifecycle {
    precondition {
      condition     = var.github_repo != ""
      error_message = "Com enable_ci = true, defina github_repo (dono/repo)."
    }
  }
}

# A identidade que o CI assume.
resource "google_service_account" "ci" {
  count = local.ci

  account_id   = "ci-deploy"
  display_name = "GitHub Actions (deploy)"
}

resource "google_project_iam_member" "ci" {
  for_each = local.ci_roles

  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.ci[0].email}"
}

# Deixa as execuções do seu repositório "virarem" a ci-deploy.
resource "google_service_account_iam_member" "ci_wif" {
  count = local.ci

  service_account_id = google_service_account.ci[0].name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github[0].name}/attribute.repository/${var.github_repo}"
}

output "ci_provider" {
  description = "Valor da variável GCP_WIF_PROVIDER no GitHub"
  value       = var.enable_ci ? google_iam_workload_identity_pool_provider.github[0].name : null
}

output "ci_service_account" {
  description = "Valor da variável GCP_CI_SERVICE_ACCOUNT no GitHub"
  value       = var.enable_ci ? google_service_account.ci[0].email : null
}
