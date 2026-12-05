# versions.tf — o "provider" diz ao Terraform com qual nuvem ele vai conversar.
# O "backend" diz onde fica o state (o arquivo onde o Terraform lembra o que já criou).
# Aqui o state fica num bucket do Cloud Storage, passado no `terraform init`.

terraform {
  required_version = ">= 1.5" # o Cloud Shell pode vir com uma versão antiga

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"
    }
    time = {
      source  = "hashicorp/time"
      version = "~> 0.12"
    }
  }

  backend "gcs" {
    prefix = "workshop"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}
