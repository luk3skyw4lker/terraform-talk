# Encerramento: apague tudo

Tudo o que o Terraform criou, ele também apaga:

```bash
terraform destroy
```

Leva menos de 1 minuto. Depois, apague o bucket do state (ele foi criado fora
do Terraform):

```bash
gcloud storage rm --recursive gs://$(gcloud config get project)-tfstate
```

Quer garantir que não vai sobrar nada? Apague o projeto inteiro:

```bash
gcloud projects delete $(gcloud config get project)
```

## O que você levou daqui

- O ciclo **escrever → plan → apply → destroy**.
- **Provider, resource, variable, output, state remoto e dependências**
  (implícitas por referência e explícitas com `depends_on`).
- Uma aplicação com IA completa: registro, dois serviços, identidades com
  menor privilégio, banco de dados e o Gemini via Vertex AI, sem nenhuma chave
  de API.

## Próximos passos

- [06-ci-para-casa.md](06-ci-para-casa.md): deploy automático a cada push pelo
  GitHub Actions, sem chaves (Workload Identity Federation).
- Mude a `instruction` ou crie uma ferramenta nova em `src/agent/`, rode o
  build e o `apply` de novo.
