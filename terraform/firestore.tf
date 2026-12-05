# firestore.tf — o banco de dados onde a API guarda o histórico de perguntas.

resource "google_firestore_database" "default" {
  name        = "(default)"
  location_id = var.region
  type        = "FIRESTORE_NATIVE"

  # Permite apagar o banco no `terraform destroy` (bom para workshop, cuidado em produção!).
  deletion_policy = "DELETE"

  depends_on = [time_sleep.apis_ready]
}
