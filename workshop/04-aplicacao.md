# Passo 4: Firestore e a API pública

```bash
git checkout step-4
terraform apply
```

## O que entrou

- `firestore.tf`: o banco onde a API guarda o histórico. O
  `deletion_policy = "DELETE"` deixa o `destroy` apagar o banco (ótimo para
  workshop; em produção, cuidado!).
- `cloudrun_api.tf`:
  - o serviço da **API**, que recebe `AGENT_URL` direto do recurso do agente
    (`google_cloud_run_v2_service.agent.uri`). Essa referência faz o Terraform
    criar o agente antes da API, sem `depends_on`;
  - `api_calls_agent`: só a `api-sa` pode chamar o agente;
  - `api_public`: qualquer pessoa (`allUsers`) pode chamar a API.

## Teste

```bash
API=$(terraform output -raw api_url)

curl -s -X POST $API/ask -H 'content-type: application/json' \
  -d '{"question":"O que é Terraform?"}'

curl -s $API/history
```

Abra a URL da API no navegador e mande para alguém do lado testar!

> Recebeu `"o agente não respondeu, tente novamente"`? Permissões novas levam
> de 1 a 4 minutos para valer (a da API foi criada no passo 3). Espere e tente
> de novo.

### Se der erro ao criar o `api_public`

Contas de empresa ou faculdade podem proibir serviços públicos (`allUsers`).
Nesse caso, apague o recurso `api_public` de `cloudrun_api.tf`, rode
`terraform apply` e acesse a API por um túnel:

```bash
gcloud run services proxy api --region us-central1 --port 8080
# em outra aba do Cloud Shell:
curl -s -X POST localhost:8080/ask -H 'content-type: application/json' -d '{"question":"oi"}'
```

### Se aparecer "cota do Gemini esgotada"

Projetos novos têm uma cota pequena do Gemini. Espere um minuto e tente de
novo. A infraestrutura está certa, é só o limite de uso.

Continua? Troque o modelo por um mais leve. O modelo é só uma variável, então
o Terraform cria uma revisão nova do agente com o valor novo:

```bash
terraform apply -var gemini_model=gemini-3.1-flash-lite
```

O mesmo vale se aparecer `"erro ao gerar resposta"`: o modelo pode não estar
liberado no seu projeto.

> ⏸️ **Pausa:** desenhe no papel o caminho de uma pergunta: quem chama quem,
> com qual service account e com qual permissão. Compare com o diagrama no
> [README](README.md).
