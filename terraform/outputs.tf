# outputs.tf — o que o Terraform mostra no final do apply.

output "registry_url" {
  description = "Endereço do Artifact Registry"
  value       = local.registry
}

output "agent_url" {
  description = "URL do agente (privada: precisa de token)"
  value       = google_cloud_run_v2_service.agent.uri
}
