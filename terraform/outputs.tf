# outputs.tf — o que o Terraform mostra no final do apply.

output "registry_url" {
  description = "Endereço do Artifact Registry"
  value       = local.registry
}
