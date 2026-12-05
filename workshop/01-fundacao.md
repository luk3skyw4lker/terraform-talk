# Passo 1: Fundação (APIs e Artifact Registry)

```bash
git checkout step-1
cd terraform    # se ainda não estiver na pasta
terraform plan
terraform apply
```

Leva uns 2 minutos (a maior parte é a espera de 60 s pelas APIs).

## O que entrou

- `apis.tf`: num projeto novo quase tudo vem desligado. Ligamos Cloud Run,
  Artifact Registry, Cloud Build, Vertex AI, Firestore e IAM com **um recurso e
  `for_each`**. O `time_sleep` espera as APIs ficarem prontas.
- `registry.tf`: o **Artifact Registry**, onde ficam as imagens dos containers.
  Repare no `depends_on`: só criamos depois das APIs.
- `outputs.tf`: o que o Terraform mostra no final (`registry_url`).

## Build das imagens

Com o registro criado, mandamos o código da API e do agente para o **Cloud
Build**, que gera as imagens na nuvem (sem Docker na sua máquina):

```bash
cd ..
gcloud builds submit --async --config cloudbuild.yaml .
cd terraform
```

O `--async` libera o terminal. O build leva uns 5 minutos e roda enquanto
seguimos. Para acompanhar: `gcloud builds list --limit 1`.

> ⏸️ **Pausa:** escreva com suas palavras o que o `depends_on` faz e por que o
> registro precisa esperar as APIs. Experimente rodar `terraform plan` de novo:
> o que ele diz?
