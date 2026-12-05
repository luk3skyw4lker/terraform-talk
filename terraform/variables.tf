# variables.tf — as entradas da nossa infraestrutura.
# Mudando estes valores, o mesmo código cria a infra em outro projeto ou região.

variable "project_id" {
  description = "ID do projeto no Google Cloud"
  type        = string
}

variable "region" {
  description = "Região onde os serviços vão rodar"
  type        = string
  default     = "us-central1"
}

variable "gemini_model" {
  description = "Modelo do Gemini usado pelo agente"
  type        = string
  default     = "gemini-3.1-flash-lite"
}

variable "image_tag" {
  description = "Tag das imagens dos containers"
  type        = string
  default     = "latest"
}
